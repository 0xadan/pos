# Criterios de interfaz y experiencia de uso para la auditoría

Sacados del material del Dueño (`~/Documents/Diseño de Interface y UX/`: Usabilidad y heurísticas, Principios de diseño, Diagrama de flujo y niveles de fidelidad, Visualización de datos, Tipos de interfaces), aplicados a un punto de venta. **No se compara contra el lienzo «POS desde cero»:** se juzga lo que hay en pantalla y cómo se usa.

La pregunta del Dueño: **¿los flujos son toscos o redundantes? ¿hay cosas que estorban a la vista?**

## 1. A quién y dónde (diseño centrado en el usuario)

- **Cajero apurado**, con cola, parado, mirando el producto y al cliente más que la pantalla. Usa lector, teclado y mouse. Repite la misma tarea cientos de veces por día.
- **Dueño**, sentado, sin apuro, revisando plata, precios, compras y facturas. Usa mouse y teclado.
- PC todo en uno, 1920×1080 (y debe andar a 1366×768). No es táctil ni móvil.
- El modelo mental es el de un almacén: ticket, fiado, caja, cierre. Las palabras de la pantalla tienen que ser esas.

## 2. Usabilidad: las cuatro preguntas (por tarea)

1. **Facilidad de aprendizaje:** ¿alguien nuevo completa la tarea la primera vez sin ayuda?
2. **Eficiencia:** ya aprendida, ¿cuántos pasos, teclas, clics y cambios de ventana lleva? ¿Sobra alguno?
3. **Eficacia:** ¿dónde es fácil equivocarse? ¿El error es grave? ¿Se puede deshacer?
4. **Recordación:** después de un mes sin usar esa pantalla, ¿se entiende sola?

## 3. Las 10 heurísticas (Nielsen), en clave de caja

1. **Estado del sistema visible:** ¿se ve siempre en qué modo está la caja, qué se cobró, qué falta, si hay conexión, si la factura salió? Toda acción responde con algo visible o sonoro.
2. **Lenguaje del usuario:** palabras de almacén, no del sistema. Una sola palabra para cada cosa.
3. **Control y libertad:** se puede arrepentir, volver atrás, deshacer, salir de cualquier ventana.
4. **Consistencia y estándares:** lo parecido se ve y se comporta igual (funcional y visual): mismas teclas, mismo lugar del botón principal, mismas palabras.
5. **Prevención de errores:** mejor impedir el error que avisarlo después. Confirmar solo lo que no se puede deshacer.
6. **Reconocer antes que recordar:** lo que se puede hacer está a la vista; no hay que acordarse de un atajo ni de un dato de otra pantalla.
7. **Flexibilidad y eficiencia:** atajos para el experto sin estorbar al nuevo.
8. **Estética y diseño minimalista:** en pantalla solo lo que sirve para la tarea y el momento. Cada dato de más compite con el que importa.
9. **Ayudar con los errores:** mensaje en lenguaje simple, que diga qué pasó y qué hacer.
10. **Ayuda:** corta, a mano, enfocada en la tarea.

Gravedad de cada problema (escala de Nielsen): **0** no es problema · **1** cosmético · **2** menor · **3** mayor, conviene arreglarlo · **4** grave, arreglar antes de usar.

## 4. Principios visuales

- **Legibilidad:** ¿se lee fácil, se entiende el orden de lectura y para qué sirve cada cosa?
- **Jerarquía:** ¿qué es lo más importante de esta pantalla para esta tarea? ¿Es lo que más se ve? ¿Hay tres cosas gritando a la vez?
- **Contraste:** el ojo va a lo de más contraste. ¿Eso es lo que importa, o es un aviso secundario?
- **Espacio negativo:** ¿hay aire entre grupos? ¿Lo cercano pertenece junto? ¿Hay zonas apretadas o huecos muertos?
- **Escala:** el tamaño dice importancia. ¿El total, el vuelto, el estado del cobro tienen el tamaño que merecen?
- **Consistencia visual:** márgenes, tamaños de letra, colores y estilos iguales entre pantallas.
- **Forma:** botones que parecen botones, campos que parecen campos.

## 5. La caja como tablero (HUD)

La información que el cajero necesita tiene que estar **siempre a la vista, sin apartar la mirada de donde pasa la acción** (el ticket). Separar:

- **Elementos informativos** (total, último ítem, modo, conexión, turno, avisos): ¿cuáles hacen falta siempre, cuáles solo a veces, cuáles nunca durante una venta?
- **Elementos interactivos** (botones, menús, campos): ¿están donde va la mano y el ojo? ¿Alguno tapa o corre algo importante?

Estorba todo lo que: tapa el ticket o el total, salta o mueve la pantalla, parpadea sin motivo, repite algo que ya se ve, queda después de dejar de ser cierto, o pide atención por algo que puede esperar al final de la venta.

## 6. Las cinco dimensiones de la interacción

1. **Palabras:** claras, pocas, sobre todo en botones.
2. **Representaciones visuales:** íconos que acompañan a la palabra, no la reemplazan.
3. **Objetos y espacio:** lector, teclado, mouse, cajón, impresora; de pie, con apuro.
4. **Tiempos:** sonidos, avisos que aparecen y se van, esperas (QR, Point, ARCA): ¿se entiende qué está pasando y cuánto falta?
5. **Comportamiento:** ¿qué frustra? ¿Qué hace dudar al cajero delante del cliente?

## 7. Flujo

Cada tarea se dibuja como **diagrama de flujo** (pantallas y pasos, cómo se pasa de una a otra). En el diagrama se marca: pasos que sobran, vueltas atrás, ventanas sobre ventanas, decisiones que el sistema podría tomar solo, datos que se piden dos veces, y callejones sin salida.

## 8. Reglas del Dueño (ganan sobre cualquier guía)

- Diseño para **mouse y teclado**, no táctil.
- **Todo a la vista:** nada de plegables ni «Más datos».
- **Cambios chicos y de a poco**, no rediseños en bloque.
- Toda acción tiene control visible además del atajo (ADR 0028). Atajo + botón no es redundancia.
- Textos en español rioplatense, cortos, sin jerga.
