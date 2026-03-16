# calculette-go

Calculette en ligne de commande écrite en Go. Évalue des expressions arithmétiques avec opérateurs, fonctions et constantes.

## Installation

```bash
go build -o calculette-go .
```

## Usage

**Argument direct**

```bash
./calculette-go "2^10"
./calculette-go "-3^4 + sqrt(pi)"
```

**Mode interactif**

```bash
./calculette-go
> sin(pi/2) + log10(100)
3
> q
```

## Opérateurs

| Opérateur       | Description                   |
| --------------- | ----------------------------- |
| `+` `-` `*` `/` | Arithmétique de base          |
| `%`             | Modulo                        |
| `^`             | Puissance (droite-associatif) |
| `-` (unaire)    | Négation                      |

## Fonctions

`sqrt` `abs` `floor` `ceil` `round` `exp` `log` `log2` `log10` `sin` `cos` `tan` `asin` `acos` `atan`

## Constantes

`pi` `e`

## Tests

```bash
go test ./...
```
