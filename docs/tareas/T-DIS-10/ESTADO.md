# Estado — T-DIS-10 Configuración en cuatro grupos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | Integrar con las otras tareas, `make test`, `make lint`, e2e de las specs afectadas y pasar `CajaPC.svelte` (línea del Asistente) a `asistente-e-ia` |
| Plan aprobado | sí (propuestas 0057 y 0056, punto 2, aprobadas por el Dueño) |
| Etapa | DIS |
| Modo | frontend, zona `pantalla-gestion` |
| Motor | claude |

## Hecho
- `SECCIONES_CONFIGURACION` con `grupo` (El local · La caja · Cobros y facturas · Seguridad y sistema), 17 secciones; `#/configuracion/opciones` entra por «Caja y teclas».
- `SubNavegacion`: prop `conGrupos` (rótulos); Configuración la usa, los demás usos no cambian.
- `Flags.svelte` se parte: `FlagsCaja` (tarjeta bajo los atajos), `Fiado`, `PreciosStock`, `FlagsCobros` (tarjeta sobre las cuentas), `AsistenteIA`, `FlagsSoloLectura` y `flagsComun.ts`. Mismo `guardarSeccion`, mismo PIN, mismos `data-testid` `flag-*`.
- `Diagnostico`: enlaces a `#/prueba-ram` y `#/prueba-teclas`.
- `PanelControl` «Cambiar días» → `#/configuracion/precios-y-stock`.
- Permisos sin cambios: el Cajero no ve Usuarios, Facturación ni Tope anual; las secciones nuevas las ve todo rol (lo que veía en Opciones).

## Reparto de llaves
| Sección | Llaves |
| :--- | :--- |
| Caja y teclas | `agrupar_escaneos`, `lector_umbral_ms`, `mas_usados`, `busqueda`; solo lectura: `reparto_enabled`, `visor_cliente_enabled` (sin tema claro) |
| Fiado | `fiado_enabled`, `fiado_plazo_dias` |
| Precios y stock | `redondeo_precio_multiplo_centavos`, `precio_desactualizado_dias`, `stock_control_global`; solo lectura: `listas_precios_enabled`, `alerta_costo_pb` |
| Cuentas de cobro | `mp_integracion_enabled`, `mp_qr_vencimiento`, `terminales`; solo lectura: `transferencia_ventana`, `politica_facturacion`, `arca_*`, `monotributo_alerta_pct`, `pendiente_cae_alerta_horas`, `cert_arca_alerta_dias`, `multi_cuit_enabled` |
| Balanza | solo lectura: `balanza_serie_enabled`, `balanza_ean` |
| PIN del Dueño | solo lectura: `pin_intentos_max` |
| Asistente e IA | `ia_module_enabled`; solo lectura: `asistente_enabled` |

## Diferencias deliberadas
- Las llaves fiscales de solo lectura quedan en «Cuentas de cobro» y no en «Facturación»: el Cajero no ve Facturación y las veía en Opciones.
- `hrefSeccionConfiguracion` acepta todavía `'opciones'` porque `CajaPC.svelte` (fuera de esta tarea) lo usa para «Ir a Configuración» del Asistente; hoy cae en «Caja y teclas».

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | Reparto de Opciones, grupos, Diagnóstico; Vitest y e2e editados (e2e sin correr) |
