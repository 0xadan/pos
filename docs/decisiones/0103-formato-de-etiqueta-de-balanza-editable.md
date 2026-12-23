# 0103 — El formato de la etiqueta de balanza se elige en Configuración

- Estado: aceptada (2026-12-23, plan «Rediseño desde cero» aprobado por el Dueño; fidelidad al lienzo); cambia el punto 4 del ADR 0025
- Tarea: T-NUE-71
- Requisitos: RF-03, RN-21

## Contexto
El ADR 0025 dejó `balanza_ean` de solo lectura en la pantalla. La lámina H-Local-y-equipos lo muestra como algo que se elige.

## Decisión
`balanza_ean` pasa a ser un flag editable que rige al instante, con PIN del Dueño y auditoría como los demás. No va en la sección `balanza` (sería guardar el mismo dato en dos archivos). La pantalla ofrece dos formatos (`formatos_balanza_ean`): prefijo 20 con el importe en pesos enteros, o con el peso en gramos. Otro formato sigue valiendo si está escrito en `features.json`, con las mismas validaciones.

## Consecuencias
Un formato mal elegido hace leer mal las etiquetas desde la lectura siguiente; queda auditado quién lo cambió.
