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

## Preguntas
### a) ¿Por qué conviene aceptar x además de * como operador? Explica qué hace la terminal con un * sin comillas y qué ocurrió en la tuya.
(Completa aquí tu respuesta con tus palabras y lo ocurrido en tu terminal.)

### b) ¿Por qué se comprueba b == 0 antes de dividir? ¿Qué crees que imprimiría tu programa si quitaras esa comprobación y ejecutaras calc 9 / 0?
(Completa aquí tu respuesta con tus palabras y tu análisis.)
