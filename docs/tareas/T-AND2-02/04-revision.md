# Revisión — T-AND2-02

## Ronda 1
| Rol | Veredicto | Qué se hizo |
| :--- | :--- | :--- |
| alcance | Aprobado | CHANGELOG aclara cuándo anda sin conexión. «Visto hace mucho» en la PC queda: es la misma marca que «lista vieja», con la palabra del costo visto |
| dinero | Aprobado | Lo que va por peso no repite «el kilo» en la cuenta: así lo dibuja la lámina 04k |
| datos | Aprobado | El globo de un costo visto viejo ya no dice «Lista» |
| seguridad | Cambios | No corresponde: la caja no registra las rutas del celular y contesta 404. Queda una prueba. `listas/confirmar` ya estaba vedada |
| caja | Cambios | Mientras guarda, la hoja no se cierra; un doble toque no guarda sin ver el proveedor |
| pruebas | Cambios | Valores exactos de ganancia (dos categorías) y redondeo; unidades de cada código; `conCostos` por rol; quién guarda; negativos |
| disenador | Cambios | Notas a 12 px y «Precios de la copia de…» |

La prueba nueva de `conCostos` encontró una falla: al salir el Dueño seguía en verdadero hasta terminar la limpieza. Corregida.

## Diferencias con la lámina que quedan
- El aviso «Costo guardado» va arriba y la franja «Sin conexión» se ve en el visor: así son los demás modos de la cámara, y no se cambia uno solo.
- El rótulo «¿Dónde lo viste?» usa la pieza común; el alto distinto viene de esa pieza.
- El precio del pack muestra decimales solo si se escriben: es el campo de importe de toda la app.
- El Encargado sin conexión ve de cuándo son los precios: es un dato útil y no muestra nada vedado.
- Con el teclado abierto en una pantalla chica la cuenta puede quedar tapada: se mira en el celular real (`PARA-EL-DUENO.md`).
- La fecha de hoy de una prueba sale del reloj de la PC, como en las otras pruebas de `cmd/server`: solo podría fallar justo a medianoche.

## Ronda 2
pruebas (7 mutaciones, 0 sobreviven), caja y disenador: aprobado. Seguridad: lo cerró la prueba del 404. Queda sin cubrir en e2e el doble toque (menor).
