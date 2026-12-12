# Revisión F4 — T-PC3-06 (ronda 1)

Informes: 04-revision-{alcance,fiscal,datos,pagos,caja,dinero,seguridad,pruebas}.md. Sin bloqueantes.

## A corregir (IMPORTANTES)
| # | Origen | Qué | Dónde |
|---|---|---|---|
| 1 | fiscal 1 + pagos | Plazo total por `Emitir` < EsperaCAE (hoy solo corta FECAESolicitar; FECompUltimoAutorizado/FECompConsultar siguen en 30 s). Publicar en orden cajón → facturación → ticket, con prueba del orden | `wsfe/cliente.go`, `fiscal/servicio/emision.go`, `pos/servicio/repartidor.go` |
| 2 | fiscal 2 | `ConError` debe ver fallas previas a reservar el número (TA, UltimoAutorizado, serie ocupada) | `hardware/adaptadores/fiscal/fuente.go` |
| 3 | datos 1 | Carrera `EstaProcesado` vs lista: leer evento primero y lista después (o mismo `EnLectura`) | `fuente.go` |
| 4 | datos 2 | Migración 0024: índice parcial por `venta_id` en `comprobante_fiscal` | `backend/migrations/` |
| 5 | caja 1 | Error de carga de facturas visible, no sección vacía | `ModalConsultarVentas.svelte` |
| 6 | caja 2 | Limpiar `comprobantes`/`telefono` al cambiar de venta y descartar respuestas viejas | `ModalConsultarVentas.svelte` |
| 7 | caja 3 | Etiqueta "Enviada" → "Abierta en WhatsApp" (o similar) | `ComprobantesVenta.svelte` |
| 8 | pruebas 1-3 | Pruebas: `sinResolver` ({false,0},{true,1}); fecha QR que cruza de día (01:30 UTC); borde `ahora == espera_cae_hasta` | tests |

## Menores a corregir de paso
URLQR exige monto > 0 y CAE no "0" (dinero 1, pruebas); `urlWhatsAppFactura` importe > 0; error del QR no se descarta (fiscal); caso `MaxQR` con URL real; solo-factura sin CAE corta sin reintentar; comentario engañoso `comprobantes.go:12`; INSERT con `entrega` sin CAE (trigger o prueba); trim de razón social.

## Decisiones / a documentar (F6, no se corrigen)
- `url_qr` lleva el documento del receptor en base64 (formato ARCA) y el enlace va en el WhatsApp (decisión 1 del Dueño): anotar en "Para revisar".
- Reinicio entre imprimir y cerrar → doble impresión (al menos una vez, ADR 0018); factura tardía no se imprime sola; TipoCbte 11 fijo hasta T-PC3-07; PUT entrega sin auditoría; IMPRESO sobrescribe sin historial.
- TA de WSAA vencido puede pasar de 10 s: queda cubierto por el plazo total del punto 1.
