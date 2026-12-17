# 08-taller3: Tienda con Agregar y Buscar

1. **De UML a Go.** Se agregó un puntero (`*`) para devolver la referencia al producto original en el slice y poder modificarlo, y un segundo retorno `error` porque Go no usa excepciones y así informa explícitamente cuando el código no existe.

2. **Puntero al elemento.** `t.Productos[1].Stock` cambió a `10` porque `p` apunta a la dirección de memoria real de ese elemento en el slice. Con `for _, p := range`, `p` sería una copia temporal y `&p` devolvería la dirección de esa copia, dejando intacto el stock original.

3. **Valor o puntero.** `Agregar` usa receptor por puntero (`t *Tienda`) porque `append` puede reasignar el slice y actualizar `t.Productos`. Si usara receptor por valor, modificaría solo una copia de `Tienda` y el producto agregado se perdería al salir del método.