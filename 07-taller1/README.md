# 07-taller1: Structs, punteros y anidación en Go

## Descripción
Este programa modela los libros de una librería en Go usando dos structs: `Autor` (`Nombre` y `Pais`) y `Libro` (`Titulo`, `Paginas`, `Precio` y el struct anidado `Autor`). También compara el paso de un struct por copia frente al paso por puntero al aplicar un descuento.

## Cómo ejecutar
Desde la carpeta `07-taller1`, ejecuta:

```bash
go run .
```

Qué imprime cada línea:
1. `l1` creado con nombres de campo (`%+v`), con `Autor` en su valor cero (`""`).
2. `l2` creado de forma posicional (`%+v`), con todos sus campos y autor.
3. Título y nuevo precio de `l1` tras modificar `l1.Precio = 10`.
4. Precio de `l2` tras llamar a `aplicarDescuentoCopia(l2, 20)`.
5. Precio de `l2` tras llamar a `aplicarDescuento(&l2, 20)`.
6. Datos de `l1` con su autor asignado (`Ana Mora`).
7. Datos de `l2` con su autor (`Rosa Vega`).

## Pruebas realizadas
Salida real al ejecutar `go run .`:

```text
{Titulo:Cuentos de la luna Paginas:180 Precio:12.5 Autor:{Nombre: Pais:}}
{Titulo:Atlas del mar Paginas:320 Precio:25 Autor:{Nombre:Rosa Vega Pais:Peru}}
Cuentos de la luna 10
copia: 25
puntero: 20
Cuentos de la luna de Ana Mora (Chile)
Atlas del mar de Rosa Vega (Peru)
```

## Preguntas

**a) ¿Por qué después de `aplicarDescuentoCopia(l2, 20)` el precio sigue en 25 y después de `aplicarDescuento(&l2, 20)` baja a 20?**
Cuando llamo a `aplicarDescuentoCopia(l2, 20)`, Go pasa una copia completa de `l2` por valor; la línea `l.Precio -= l.Precio * pct / 100` solo cambia el campo de esa copia local y el original no se entera, por lo que `l2.Precio` sigue en `25`. En cambio, al llamar a `aplicarDescuento(&l2, 20)`, envío la dirección de memoria de `l2` (`*Libro`); la función modifica el libro real (Go desreferencia `l.Precio` automáticamente) y el precio baja a `20`.

**b) ¿Qué mensaje te da Go si llamas `aplicarDescuento(l2, 20)` sin el `&`, y qué te dice ese mensaje sobre lo que espera la función?**
Al quitar `&` y ejecutar `go build`, Go devolvió:

```text
# taller1
.\main.go:42:19: cannot use l2 (variable of struct type Libro) as *Libro value in argument to aplicarDescuento
```

Ese mensaje indica un error de tipos: la firma `func aplicarDescuento(l *Libro, pct float64)` espera obligatoriamente un puntero a `Libro` (`*Libro`, obtenido con `&l2`) y no acepta un valor de tipo `Libro` directamente.
