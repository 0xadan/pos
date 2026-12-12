# Revisión de alcance — T-PC3-06 (diff 023d059..HEAD)

Veredicto: **sin BLOQUEANTES**. El alcance cubre el *Acepta* (golden de Factura C + `wa.me` con enlace del comprobante) y RF-55/RN-13 (trazabilidad: 2/2).

## BLOQUEANTE
Ninguno.

## IMPORTANTE
1. Cierre documental pendiente (F6), imprescindible antes de mergear: no existen `docs/decisiones/0043-factura-impresa-entrega.md` (la citan el código y los comentarios, p. ej. `backend/internal/fiscal/adaptadores/wsfe/cliente.go:PlazoSolicitarCAE`), ni la entrada en `CHANGELOG.md`, ni la actualización de `CLAUDE.md` (Hardware: factura, espera del CAE, plazo de 8 s). El ADR debe incluir: "Según ticket Nº" (a ver con el contador), el hueco de la factura del cobro de cuenta, el plazo de 8 s de `FECAESolicitar` y que la renovación de TA en WSAA todavía puede pasar de 10 s.
2. `docs/tareas/AUTONOMO.md`: la enmienda 8 y el desvío 5 de `04-implementacion-backend.md` deben quedar en "Para revisar" (domicilio/IIBB/inicio como mínimos de 11.1; TA de WSAA) y la prueba [Persona] del QR en "Para el Dueño". Hoy está la nota de la Parada 1 pero no estas.

## MENOR
1. `backend/internal/fiscal/adaptadores/wsfe/cliente.go` (+ `cliente_plazo_cae_test.go`) no figura en la tabla de archivos del plan. Está justificado (decisión del Dueño de 8 s, anotada en `04-implementacion-backend.md` y `ESTADO.md`), pero conviene reflejarlo en el ADR. No cambia comportamiento visible salvo el timeout de FECAESolicitar.
2. `backend/internal/pos/adaptadores/http/cobro_test.go`: el diff mezcla un reformateo de alineación de comentarios con el cableado `conAPIComprobantes`. Inofensivo.
3. Nombres del plan vs. código (`ListarPorVenta`/`DatosImpresion` -> `ListarComprobantesVenta`/`ObtenerComprobanteEmitido`): sin impacto, pero `02-plan.md` queda desactualizado respecto de la tabla de archivos.
4. `04-implementacion-backend.md` (Pendiente): no hay prueba punta a punta en `cmd/server` (venta -> `impresora-falsa.bin`); la cubren Playwright (`consultar-ventas-factura.spec.ts`) y los golden. Aceptable.
5. El plan decía "El modo Siempre/Nunca/Preguntar rige también para facturas": verificar en revisión de caja que el modo "Nunca" no imprima facturas (fuera de mi checklist; no lo audité en profundidad).

## Verificado
- `docs/analisis-funcional.md`: único cambio en el rango es el commit 2968c1a (propuesta 0031 aprobada, v3.6: texto de RN-09 y dos escenarios `@PC-3`); ninguna otra tarea lo toca. `docs/propuestas/0031` solo cambia el estado.
- Sin dependencias nuevas (`go.mod` y `package.json` sin cambios); sin cambios en `config/`.
- Sin teclas nuevas ni cambios en la ayuda `H`; la UI usa botones (Imprimir factura, Enviar por WhatsApp, No la quiere) como pide ADR 0028.
- Nada de PC-4+: sin visor (RF-52), sin Nota de Crédito (T-PC3-07), sin pantalla Fiscal (T-PC3-08), sin envío automático de WhatsApp (S9; es un enlace `<a>` que abre el operador). La factura del cobro de cuenta (`Alt+W`, CP-47) queda excluida a propósito, según la enmienda 1.
- Enmiendas 1-8 reflejadas en el diff: sin concepto "Cobro de cuenta", `urlWhatsAppFactura` devuelve `null` sin teléfono, espera del CAE acotada, leyenda también en reimpresión, `MarcarImpresos` no pisa (`soloSiVacia`), QR con números en JSON, Playwright de `Alt+T` presente, emisor con línea omitida.
- Migración 0023 nueva y 0019 intacta (no se editan migraciones aplicadas).
- Los escenarios `@PC-3` del maestro no citan RF-55; los de HU-08/HU-21 son de otras tareas. Se verifica por *Acepta* y RF/RN.
