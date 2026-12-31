# Análisis — T-AND3-04

## En alcance
- **RF-96:** modo Control del escáner: precio vigente, «¿El cartel de la góndola dice lo mismo?», «Sí, está bien» o «No, imprimir»; cuenta de controlados y mal; cuándo se controló cada producto y ofrecer primero el más viejo.
- **RF-15:** la etiqueta sale en el momento. **RN-29:** sin conexión se anota y sube sola.
- *Acepta:* una lectura marcada «No, imprimir» manda la etiqueta y queda anotado cuándo se controló el producto.
- Lámina: `04b-pantallas.html`, «Cámara · Control de góndola». Sin escenario Gherkin ni CP propios.

## Ya existe
- La cámara con modos, la cola de anotaciones (clave única, una sola vez) y la impresión de etiquetas desde el celular.

## Huecos, decididos por delegación
1. **Quién controla:** Dueño, Cajero y Encargado, los mismos que imprimen etiquetas. No lleva PIN ni auditoría: no está en RN-21.
2. **Sin conexión:** se anota y la etiqueta queda pedida. RN-29 no lo nombraba: propuesta 0184.
3. **Dónde se guarda:** tabla de solo agregado `control_gondola` (7.2, propuesta 0184), con el precio que se comparó.
4. **Dónde se ofrece lo más viejo:** una lista en Imprimir › Control de góndola, por rubro. Falta lámina: `04r`.
5. **La cuenta** es de la recorrida: vive en memoria, por persona y por día. Repetir un producto no lo cuenta dos veces; vale la última respuesta.
6. **Qué no se controla:** lo que no tiene precio fijo (no lleva etiqueta) y lo dado de baja.
7. **Con la pregunta abierta no se lee otro código:** se podría contestar por el producto equivocado.
