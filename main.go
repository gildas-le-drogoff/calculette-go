package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"unicode"
)

var fonctionsNommees = map[string]func(float64) float64{
	"sqrt":  math.Sqrt,
	"abs":   math.Abs,
	"floor": math.Floor,
	"ceil":  math.Ceil,
	"round": math.Round,
	"log":   math.Log,
	"log2":  math.Log2,
	"log10": math.Log10,
	"sin":   math.Sin,
	"cos":   math.Cos,
	"tan":   math.Tan,
	"asin":  math.Asin,
	"acos":  math.Acos,
	"atan":  math.Atan,
	"exp":   math.Exp,
}

var constantes = map[string]float64{
	"pi": math.Pi,
	"e":  math.E,
}

// Priorités uniquement pour les opérateurs binaires.
func priorite(op string) int {
	switch op {
	case "+", "-":
		return 1
	case "*", "/", "%":
		return 2
	case "^":
		return 3
	}
	return 0
}

func droiteAssociatif(op string) bool {
	return op == "^"
}

func estBinaire(op string) bool {
	return priorite(op) > 0
}

func prioriteEffective(op string) int {
	if op == "neg" {
		return 3 // même niveau que "^", sera traité comme droite-associatif
	}
	return priorite(op)
}

func estDroiteAssociatifEtendu(op string) bool {
	return op == "^" || op == "neg"
}

func tokeniser(expr string) []string {
	var tokens []string
	var courant strings.Builder
	flush := func() {
		if courant.Len() > 0 {
			tokens = append(tokens, courant.String())
			courant.Reset()
		}
	}
	runes := []rune(expr)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if unicode.IsLetter(c) {
			flush()
			for i < len(runes) && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i])) {
				courant.WriteRune(runes[i])
				i++
			}
			i--
			flush()
		} else if unicode.IsDigit(c) || c == '.' {
			courant.WriteRune(c)
		} else {
			flush()
			if !unicode.IsSpace(c) {
				tokens = append(tokens, string(c))
			}
		}
	}
	flush()
	return tokens
}

func evaluer(expr string) (float64, error) {
	tokens := tokeniser(expr)
	var sortie []string
	var operateurs []string

	appliquer := func() error {
		if len(operateurs) == 0 {
			return fmt.Errorf("expression invalide")
		}
		op := operateurs[len(operateurs)-1]
		operateurs = operateurs[:len(operateurs)-1]

		if op == "neg" {
			if len(sortie) < 1 {
				return fmt.Errorf("expression invalide (neg)")
			}
			a, _ := strconv.ParseFloat(sortie[len(sortie)-1], 64)
			sortie[len(sortie)-1] = strconv.FormatFloat(-a, 'f', -1, 64)
			return nil
		}
		if fn, ok := fonctionsNommees[op]; ok {
			if len(sortie) < 1 {
				return fmt.Errorf("expression invalide (%s)", op)
			}
			a, _ := strconv.ParseFloat(sortie[len(sortie)-1], 64)
			sortie[len(sortie)-1] = strconv.FormatFloat(fn(a), 'f', -1, 64)
			return nil
		}
		if len(sortie) < 2 {
			return fmt.Errorf("expression invalide")
		}
		b, _ := strconv.ParseFloat(sortie[len(sortie)-1], 64)
		a, _ := strconv.ParseFloat(sortie[len(sortie)-2], 64)
		sortie = sortie[:len(sortie)-2]
		var res float64
		switch op {
		case "+":
			res = a + b
		case "-":
			res = a - b
		case "*":
			res = a * b
		case "/":
			if b == 0 {
				return fmt.Errorf("division par zéro")
			}
			res = a / b
		case "%":
			res = math.Mod(a, b)
		case "^":
			res = math.Pow(a, b)
		default:
			return fmt.Errorf("opérateur inconnu : %s", op)
		}
		sortie = append(sortie, strconv.FormatFloat(res, 'f', -1, 64))
		return nil
	}

	// Dépile les opérateurs binaires selon priorité/associativité.
	// N'affecte pas les unaires (neg, fonctions nommées).
	depilerBinaires := func(tok string) error {
		for len(operateurs) > 0 {
			top := operateurs[len(operateurs)-1]
			if top == "(" {
				break
			}
			ptop := prioriteEffective(top)
			ptok := priorite(tok)
			if ptop > ptok || (ptop == ptok && !droiteAssociatif(tok)) {
				if err := appliquer(); err != nil {
					return err
				}
			} else {
				break
			}
		}
		return nil
	}

	attendValeur := true

	for _, tok := range tokens {
		if v, ok := constantes[tok]; ok {
			sortie = append(sortie, strconv.FormatFloat(v, 'f', -1, 64))
			attendValeur = false
			continue
		}
		if _, ok := fonctionsNommees[tok]; ok {
			operateurs = append(operateurs, tok)
			attendValeur = true
			continue
		}
		switch tok {
		case "(":
			operateurs = append(operateurs, "(")
			attendValeur = true
		case ")":
			// Dépiler jusqu'à la parenthèse ouvrante, unaires inclus.
			for len(operateurs) > 0 && operateurs[len(operateurs)-1] != "(" {
				if err := appliquer(); err != nil {
					return 0, err
				}
			}
			if len(operateurs) == 0 {
				return 0, fmt.Errorf("parenthèses non équilibrées")
			}
			operateurs = operateurs[:len(operateurs)-1] // retire "("
			// Appliquer la fonction nommée ou neg qui précède immédiatement la "(".
			if len(operateurs) > 0 {
				top := operateurs[len(operateurs)-1]
				if top != "(" && !estBinaire(top) {
					if err := appliquer(); err != nil {
						return 0, err
					}
				}
			}
			attendValeur = false
		case "-":
			if attendValeur {
				// Moins unaire : priorité effective = juste sous "^" (droite-associatif).
				// On le pousse sans dépiler quoi que ce soit.
				operateurs = append(operateurs, "neg")
				// attendValeur reste true
			} else {
				if err := depilerBinaires(tok); err != nil {
					return 0, err
				}
				operateurs = append(operateurs, tok)
				attendValeur = true
			}
		case "+", "*", "/", "%", "^":
			if err := depilerBinaires(tok); err != nil {
				return 0, err
			}
			operateurs = append(operateurs, tok)
			attendValeur = true
		default:
			if _, err := strconv.ParseFloat(tok, 64); err != nil {
				return 0, fmt.Errorf("token inconnu : %s", tok)
			}
			sortie = append(sortie, tok)
			attendValeur = false
		}
	}

	for len(operateurs) > 0 {
		if operateurs[len(operateurs)-1] == "(" {
			return 0, fmt.Errorf("parenthèses non équilibrées")
		}
		if err := appliquer(); err != nil {
			return 0, err
		}
	}

	if len(sortie) != 1 {
		return 0, fmt.Errorf("expression invalide")
	}
	return strconv.ParseFloat(sortie[0], 64)
}

func main() {
	args := os.Args[1:]
	if len(args) > 0 {
		expr := strings.Join(args, " ")
		res, err := evaluer(expr)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Erreur :", err)
			os.Exit(1)
		}
		fmt.Println(res)
		return
	}

	fmt.Println("Calculette Go — tapez 'q' pour quitter")
	fmt.Println("Fonctions : sqrt abs floor ceil round log log2 log10 sin cos tan asin acos atan exp")
	fmt.Println("Constantes : pi e")
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		ligne := strings.TrimSpace(scanner.Text())
		if ligne == "q" || ligne == "quit" {
			break
		}
		if ligne == "" {
			continue
		}
		res, err := evaluer(ligne)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Erreur :", err)
		} else {
			fmt.Println(res)
		}
	}
}
