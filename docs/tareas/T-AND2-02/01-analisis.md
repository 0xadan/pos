# Análisis — T-AND2-02

## En alcance
| ID | Qué |
| :--- | :--- |
| RF-42 | Calculadora de pack en el modo Mayorista del escáner: cuánto sale cada uno, diferencia contra el último costo y precio con la ganancia habitual (solo al Dueño). «Guardar este costo»: cotización con fecha y proveedor |
| RF-23, RF-24 | Modo Mayorista de la cámara; calcular sin conexión con la copia guardada |
| RN-17 | La cotización nunca cambia el costo real |
| RN-30, RF-95 | El Encargado no ve ganancias; sin conexión los costos los ve solo el Dueño |
| HU-10 | Escenario «Escaneo en el mayorista» |
| CP-18, CP-113 | Criterio de aceptación |

## Ya estaba hecho
La cámara y el lector WASM (`zxing-wasm`, ADR 0145, T-AND1-02), la copia de datos (ADR 0148) y las cotizaciones de listas (RF-17). No hace falta ninguna librería.

## Fuera de alcance
- Cola para guardar el costo sin conexión (RN-29): T-AND2-05. Consultarle al Dueño por WhatsApp («Avisarle», RF-78) y el segundo escenario de HU-10: T-AND2-03.
- Modos Foto y Control: AND-3.

## Reglas
Centavos enteros y el mismo redondeo que la PC (vectores compartidos). Clave única por guardado. Costos y ganancia, nunca al Cajero. La copia manda la ganancia de cada categoría solo al Dueño. Las cotizaciones no van a la auditoría (documento maestro, CU-03).

## Huecos y cómo se resolvieron
1. RF-24 no nombra la ganancia habitual entre lo que se guarda, pero HU-10 pide el precio sugerido sin conexión: propuesta 0180.
2. RF-42 no dice quién puede guardar el costo: solo el Dueño (RN-30 no se lo da al Encargado).
3. No dice si el precio del pack es con impuestos: se pide el precio final y se guarda así.
