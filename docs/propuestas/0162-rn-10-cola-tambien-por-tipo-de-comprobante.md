# Propuesta 0162 — RN-10: la cola de ARCA es por CUIT, punto de venta y tipo de comprobante

- Estado: aprobada por el Dueño (2026-12-27) y aplicada al documento maestro (v3.41)
- Detectada en: auditoría del 2026-12-26, B-067 (DOC-06); tarea de cierre T-NUE-153
- Sección del documento maestro: RN-10 (y el paso 2 del CU del worker fiscal, en la sección de casos de uso de facturación)

## Motivo

RN-10 dice «una cola por CUIT + Punto de Venta». El código (y el ADR 0039, que es la decisión vigente) hace la cola por CUIT + punto de venta + tipo de comprobante: un número en vuelo por serie, con un índice único parcial sobre `(cuit, punto_venta, tipo_cbte)` (`backend/migrations/0019_comprobante_fiscal.sql`). El texto del maestro es más estrecho que la regla real. CLAUDE.md ya dice la versión completa («Una cola por CUIT + Punto de Venta + tipo de comprobante (ADR 0039)»), así que el maestro es el único que queda atrás.

Con la versión actual del maestro, alguien podría pensar que una Factura C y una Nota de Crédito del mismo CUIT y PV deben esperar una a la otra, y que el código lo incumple.

## Texto actual

> * **RN-10 (Secuencialidad ARCA):** Una cola por **CUIT + Punto de Venta**; antes de reintentar se consulta si el número ya tiene CAE.

Y en el CU del worker fiscal, paso 2:

> 2. Encola cada comprobante en la cola del CUIT + Punto de Venta (RN-10). Obtiene el TA cacheado de WSAA (renueva si venció).

## Texto propuesto

> * **RN-10 (Secuencialidad ARCA):** Una cola por **CUIT + Punto de Venta + tipo de comprobante** (cada serie emite de a un número por vez); antes de reintentar se consulta si el número ya tiene CAE.

Y en el paso 2 del CU del worker fiscal:

> 2. Encola cada comprobante en la cola del CUIT + Punto de Venta + tipo de comprobante (RN-10). Obtiene el TA cacheado de WSAA (renueva si venció).

## Impacto

- Requisitos / CP: RN-10 y CP-24 (secuencialidad): el texto nuevo describe lo que ya prueban las pruebas de la emisión. Ningún CP cambia.
- Tareas del plan: ninguna. Es solo una corrección de texto.
- Código ya hecho: nada que cambiar. El código ya cumple el texto propuesto (ADR 0039, índice `comprobante_fiscal_en_vuelo`).

## Alternativas

- Dejar RN-10 como está y aclarar solo en ADR 0039. Se descarta: el maestro es la fuente de requisitos y ahí queda la contradicción.
- Cambiar el código para que la cola sea solo por CUIT + PV. Se descarta: rompería la regla de ADR 0039 (una factura de un tipo no tiene por qué frenar a otra) sin ningún motivo de negocio.
