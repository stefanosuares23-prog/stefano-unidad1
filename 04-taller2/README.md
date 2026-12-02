# 04-taller2 — Calculadora CLI en Go

## Descripción
Calculadora de línea de comandos (`calc <a> <operador> <b>`) que valida argumentos, convierte operandos con `strconv.ParseFloat`, evalúa operaciones con `switch` y reporta errores en `stderr`.

## Cómo ejecutar
- `go run . <a> <operador> <b>` o compilando con `go build -o calc.exe .` y ejecutando `.\calc.exe ...`.
- Código `0`: éxito.
- Código `1`: error de operando, operador no soportado o división entre cero.
- Código `2`: número de argumentos incorrecto.

## Pruebas realizadas
| Comando | Salida obtenida | Código |
| :--- | :--- | :--- |
| `calc 12.5 x 4` | `12.5 x 4 = 50` | `0` |
| `calc 7 - 10` | `7 - 10 = -3` | `0` |
| `calc 9 / 2` | `9 / 2 = 4.5` | `0` |
| `calc 2 "*" 3` | `2 * 3 = 6` | `0` |
| `calc 9 / 0` | `error: división por cero` (en `stderr`) | `1` |
| `calc 3 % 2` | `operador no soportado: "%"` (en `stderr`) | `1` |
| `calc a + 1` | `los operandos deben ser números` (en `stderr`) | `1` |
| `calc 5 +` | `uso: calc <a> <+|-|x|*|/> <b>` (en `stderr`) | `2` |

## Preguntas
### a) ¿Por qué conviene aceptar x además de * como operador? Explica qué hace la terminal con un * sin comillas y qué ocurrió en la tuya.
En muchas terminales, un `*` sin comillas se expande como comodín con los nombres de archivos de la carpeta antes de pasar argumentos al programa, mientras que `x` no requiere comillas. Aceptar `"x"` en `case "x", "*":` facilita escribir multiplicaciones sin depender de comillas.

### b) ¿Por qué se comprueba b == 0 antes de dividir? ¿Qué crees que imprimiría tu programa si quitaras esa comprobación y ejecutaras calc 9 / 0?
En mi `main.go`, dentro de `case "/"` del `switch op := os.Args[2]; op`, reviso `if b == 0` antes de calcular `r = a / b` para evitar que el programa reporte un resultado inválido como éxito; en su lugar escribe `error: división por cero` en `os.Stderr` y termina con `os.Exit(1)`. Si quitara esa comprobación y ejecutara `calc 9 / 0`, la operación `9 / 0` con `float64` en Go imprimiría `9 / 0 = +Inf` y terminaría con código `0`.


