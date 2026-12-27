# Propuesta 0155 — Android: góndola, depósito y anotar sin conexión

- Estado: aprobada por el Dueño (2026-12-27); aplicada al maestro (v3.39) y al plan
- Detectada en: diseño de la fase Android (`docs/diseno/android/01-alcance.md` §3.3; ideas N1, N2, N3, N6 y N8 elegidas por el Dueño el 2026-12-26)
- Sección del documento maestro: RF-17, RF-18, RF-19, RF-24, RF-42, RN-17, RN-21, casos de prueba
- Láminas: `04b-pantallas.html` (calculadora de pack, Control de góndola, Contar stock, Recibir mercadería, Datos en el celular)
- Los números nuevos (RF, RN, CP) quedaron como están escritos acá al aplicarla (v3.39).

## Motivo

Cinco cosas que con el celular en la mano se hacen mucho mejor que en la PC y que hoy el documento no tiene:

1. La calculadora de pack (RF-42) hace la cuenta y la tira: el costo que se vio en el mayorista no queda en ningún lado.
2. Sin conexión no se puede anotar nada, y en el mayorista casi nunca hay conexión con el local.
3. No hay forma de recorrer una góndola comprobando que el cartel diga el precio correcto.
4. El stock se ajusta de a un producto, entrando a cada ficha (RF-19).
5. Un pedido se marca «Llegó» entero (RF-18): no se controla renglón por renglón lo que baja del camión.

## Texto actual

> | **RF-42** | Calculadora pack/bulto en Modo Mayorista. | Should | AND-2 | OBJ-07 |

Lo demás no existe.

## Texto propuesto

> | **RF-42** | Calculadora pack/bulto en Modo Mayorista: con las unidades y el precio del pack muestra cuánto sale cada uno, la diferencia contra el último costo y el precio de venta que daría con la ganancia habitual (solo al Dueño). **«Guardar este costo» lo deja como costo visto: una cotización con fecha y proveedor que entra en la comparación de RF-17 y nunca cambia el costo real (RN-17).** | Should | AND-2 | OBJ-07 |

> | **RF-96** | **Control de góndola.** En el modo Control del escáner, cada lectura muestra el precio vigente y pregunta si el cartel dice lo mismo: «Sí, está bien» o «No, imprimir» (manda la etiqueta en el momento, RF-15). Lleva la cuenta de cuántos se controlaron y cuántos estaban mal, y guarda cuándo se controló cada producto para ofrecer primero lo que hace más tiempo no se mira. | Could | AND-3 | OBJ-04 |

> | **RF-97** | **Conteo de stock.** El Dueño o un cajero escanea productos seguidos y carga cuántos hay; la pantalla muestra lo que dice el sistema y marca las diferencias. Nada cambia hasta «Aplicar el conteo», que pide el PIN del Dueño y genera un ajuste de stock por cada diferencia (RF-19), auditado. Un conteo sin aplicar se puede retomar o descartar. | Could | AND-3 | OBJ-04 |

> | **RF-98** | **Recepción por renglón.** En un pedido enviado (RF-18), «Recibir» en el celular lista lo pedido para tildar lo que llegó y corregir la cantidad; «Llegó todo» tilda el resto. Admite la foto del remito. Al terminar abre la compra con lo recibido y el último costo, como «Llegó» de RF-18, y deja anotado lo que faltó. | Could | AND-3 | OBJ-05 |

> * **RN-29 (Anotar sin conexión):** sin conexión con el local, el celular guarda para subir después solo anotaciones que no mueven plata ni precios: respuestas de una compra encargada, faltantes, costos vistos, fotos, notas de turno, vencimientos y pedidos de etiqueta. Cada una lleva su clave única y sube una sola vez al volver. Si el sistema la rechaza (por ejemplo, el producto se dio de baja), el celular dice por qué y deja reintentar o descartar. Cambiar un precio, cobrar una deuda o aplicar un conteo piden conexión. Las ventas sin sistema tienen su propia regla (RN-28, propuesta 0154).

Casos de prueba nuevos:

> | **CP-113** | Costo visto (RF-42, RN-17) | Pack x 12 a $26.400,00 guardado | Aparece en la comparación como cotización de $2.200,00; el costo del producto no cambia. | Positivo |
> | **CP-114** | Anotación repetida (RN-29) | La misma anotación sube dos veces | Se aplica una sola vez. | Negativo |
> | **CP-115** | Anotación rechazada (RN-29) | Etiqueta de un producto dado de baja | El celular muestra el motivo y permite descartarla. | Negativo |
> | **CP-116** | Conteo sin PIN (RF-97) | Conteo con una diferencia, sin aplicar | El stock no cambia; al aplicar con PIN queda un ajuste por la diferencia. | Positivo/Negativo |
> | **CP-117** | Recepción con faltante (RF-98) | Pedido de 2 packs, llegó 1 | La compra se abre con 1 y el pedido anota que faltó 1. | Positivo |

## Impacto

- Requisitos / CP: RF-42; RF-96 a RF-98, RN-29 y CP-113 a CP-117 nuevos. RN-21 suma `CONTEO_APLICADO`.
- Tareas del plan: T-AND2-02 suma «Guardar este costo»; tarea nueva T-AND2-05 «Anotar sin conexión» (antes de la compra encargada, propuesta 0153); tareas nuevas en AND-3 para control de góndola, conteo y recepción.
- Código ya hecho: cotizaciones separadas de costos (RF-17), ajuste de stock de a uno, «Llegó» entero y etiquetas ya existen y se reutilizan. Falta: alta de una cotización suelta, registro de control, conteo en tanda, recepción por renglón y la ruta que recibe anotaciones en lote. Migraciones nuevas.
- Prioridad: RN-29 y el costo visto son necesarios para el mayorista (AND-2). RF-96 a RF-98 son «Could»: se pueden aprobar ahora y programar al final.

## Alternativas

- Sin backend: el costo visto queda solo en el celular; el control de góndola funciona pero no recuerda qué se controló; el stock se sigue ajustando de a uno; la recepción es «Llegó» entero más la lectura de la boleta.
- Guardar para después también los cambios de precio: descartada; dos personas se pueden pisar y la etiqueta saldría con un precio que la caja todavía no tiene.
