# 0112 — Lo facturado fuera del sistema suma al tope del monotributo

- Estado: aceptada (2026-12-24; decisión del Dueño)
- Origen: propuesta 0117
- Requisitos: RF-11, RN-02, RN-21

## Decisión
- Tabla `facturado_externo` (CUIT, mes `AAAA-MM`, centavos; migración `facturado_externo`). Es configuración, no de registro: se cambia y se borra, con el PIN del Dueño y el valor anterior en la auditoría (`CONFIGURACION_CAMBIADA`, entidad `facturado_externo`).
- **Qué meses cuentan:** todo mes con algún día dentro de la ventana de 12 meses del tope (hoy 2026-12-24: de 2025-12 a 2026-12). El mes más viejo entra entero aunque esté adentro a medias: la alerta puede llegar antes, nunca tarde.
- `facturado_centavos` pasa a ser el total y se agregan `facturado_sistema_centavos` y `facturado_afuera_centavos`. El total alimenta el porcentaje, la alerta, el margen, el CUIT sugerido, la proyección (que arranca en el mes cargado más viejo), el informe de salud y la columna de 12 meses de la conciliación.
- No se cruza con los comprobantes propios: el Dueño carga solo lo que no salió de este sistema.
- **Aviso de lo que falta** (auditoría 2026-12-25, D10): «Hoy» avisa, por cada CUIT activo, si no tiene tope vigente (`TOPE_SIN_CARGAR`) y si no tiene ningún mes cargado (`FACTURADO_AFUERA_SIN_CARGAR`). El segundo se apaga al cargar un mes o con «No facturé nada afuera» (`POST /api/fiscal/cuits/{cuit}/facturado-externo/nada`, columna `cuit_monotributo.sin_facturado_externo`), que equivale a declarar cero y por eso pide el PIN y se audita. No salen en la banda de la caja ni en el Cierre Z.

## Alternativas
- Contar solo los meses que empiezan dentro de la ventana: se queda corto.
- Prorratear el mes del borde: inventa una distribución que no se conoce.
