# Propuesta 0057 — Configuración en cuatro grupos y «Opciones» repartida

- Estado: aprobada y aplicada (2026-12-18, v3.15)
- Detectada en: análisis de pantallas y flujos pedido por el Dueño (2026-12-18)
- Sección del documento maestro: 11 (fila «Configuración»); 10.5 no cambia

## Motivo
Configuración tiene 14 secciones en una sola columna, sin orden que se entienda: Comercio, Impresora, Impresión, Caja y teclas, Genéricos, Balanza, PIN del Dueño, Usuarios, Cuentas de cobro, Cobros recibidos, Facturación, Tope anual, Backup y Opciones.

«Opciones» es la que peor queda. Junta llaves de temas distintos y obliga a adivinar que algo está ahí:
- del fiado: `fiado_enabled`, `fiado_plazo_dias`;
- de la caja: `agrupar_escaneos`, `lector_umbral_ms`, `mas_usados`, `busqueda`;
- de los precios: `redondeo_precio_multiplo_centavos`, `precio_desactualizado_dias`;
- de los cobros: `mp_integracion_enabled`, `mp_qr_vencimiento`, `terminales`;
- sueltas: `stock_control_global`, `ia_module_enabled`.

Además separa «Se pueden cambiar» de «Solo lectura · se cambian en su etapa», un rótulo que ya no dice nada con las etapas PC-1 a PC-6 cerradas. Ya hay pantallas que mandan a «Opciones» para cambiar un solo número (Control › «Cambiar días»).

## Texto actual
Sección 11:
> | Configuración | Feature flags, atajos, impresora, datos del comercio, genéricos, cuentas de cobro (con comisiones por medio, RN-26), PIN del Dueño, backups, actualización (usuarios Cajero en PC-4) | PC-1/PC-4 |

## Texto propuesto
Sección 11:
> | Configuración | En cuatro grupos. **El local:** datos del comercio, impresora, impresión, balanza. **La caja:** atajos y lector, genéricos, búsqueda y más usados, fiado, precios y stock. **Cobros y facturas:** cuentas de cobro (con comisiones por medio, RN-26), cobros recibidos, facturación, tope anual. **Seguridad y sistema:** PIN del Dueño, usuarios Cajero (PC-4), backups, asistente e IA, actualización, diagnóstico. Cada feature flag se cambia en la sección de su tema | PC-1/PC-4 |

Cómo quedan las secciones:

| Grupo | Secciones | Llaves que recibe de «Opciones» |
|---|---|---|
| El local | Comercio · Impresora · Impresión · Balanza | — |
| La caja | Caja y teclas · Genéricos · Fiado · Precios y stock | `agrupar_escaneos`, `lector_umbral_ms`, `mas_usados`, `busqueda` → Caja y teclas; `fiado_enabled`, `fiado_plazo_dias` → Fiado; `redondeo_precio_multiplo_centavos`, `precio_desactualizado_dias`, `stock_control_global` → Precios y stock |
| Cobros y facturas | Cuentas de cobro · Cobros recibidos · Facturación · Tope anual | `mp_integracion_enabled`, `mp_qr_vencimiento`, `terminales` → Cuentas de cobro |
| Seguridad y sistema | PIN del Dueño · Usuarios · Backup · Asistente e IA · Diagnóstico | `ia_module_enabled` (y `asistente_enabled`) → Asistente e IA |

- «Opciones» desaparece. Las llaves que hoy son de solo lectura se muestran en su sección, con la misma nota.
- «Diagnóstico» es la sección de la propuesta 0056 (pruebas de memoria y de teclas).
- La ruta `#/configuracion/opciones` lleva a «Caja y teclas», para que los enlaces viejos no queden rotos.

## Impacto
- Requisitos / CP: ninguno. Cada cambio sigue auditado y con PIN según RN-21; `config/features.json` y la API no cambian.
- Tareas del plan: tarea de diseño nueva (puede ser la misma que 0053–0055). La reubicación exacta de cada llave se cierra en el dibujo.
- Código ya hecho:
  - `lib/gestion.ts` (`SECCIONES_CONFIGURACION` con grupo), `SubNavegacion.svelte` (rótulos de grupo), `views/Configuracion.svelte`.
  - `Flags.svelte` (323 líneas) se parte en piezas por tema; `guardarSeccion` no cambia.
  - `PanelControl.svelte` («Cambiar días» pasa a `#/configuracion/precios-y-stock`).
  - e2e de configuración que entran por `subnav-opciones` y los `flag-*`: los identificadores de cada llave se mantienen; cambia la sección donde se buscan.
- Depende de: nada.

## Alternativas
- **Solo agrupar, sin repartir «Opciones»**: es la mitad del trabajo y ordena el menú, pero «Opciones» sigue siendo el cajón donde hay que buscar.
- **Pestañas arriba en vez de grupos en la columna**: cuatro pestañas y adentro la lista corta. Suma un clic para llegar a cada sección.
