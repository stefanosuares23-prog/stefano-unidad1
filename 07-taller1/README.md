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
