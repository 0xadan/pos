# T-PC3-06: revisión de seguridad

Alcance: `git diff 023d059..HEAD`. Solo lectura.

## BLOQUEANTE
Ninguno.

## IMPORTANTE
1. `backend/internal/fiscal/dominio/qr.go:47-48` y `backend/internal/fiscal/adaptadores/http/comprobantes.go:12,26`.
   `comprobanteSalida` omite `doc_tipo` y `doc_nro`, y el comentario lo declara. Pero `url_qr` lleva `tipoDocRec` y
   `nroDocRec` en el JSON base64 (formato ARCA). Cualquier cliente con sesión de dispositivo recibe el documento
   del receptor decodificando `url_qr`. El mismo enlace va en el texto de WhatsApp
   (`frontend/src/lib/whatsapp.ts`, `urlWhatsAppFactura`).
   - El QR es el estándar de ARCA y el ticket impreso lo lleva igual. Con el QR impreso, el DNI entrega al cliente
     su propio dato, así que es aceptable en la factura.
   - Para el WhatsApp es un riesgo si el teléfono cargado es de otra persona o está mal escrito. Hay que decidir y
     documentar:
     (a) aceptar, porque lo recibe el propio cliente y solo abre el chat, sin enviar nada (S9); o
     (b) no mandar `url_qr` en el texto del WhatsApp.
   - En cualquier caso, corregir el comentario y el 04-implementacion para que no digan "sin documento": el
     documento sí viaja en `url_qr`.

## MENOR
1. `backend/internal/fiscal/servicio/entrega.go:70` (`RegistrarEntrega`, PUT `/entrega`) no deja rastro en
   `LOG_AUDITORIA`. Es una marca de entrega, no una acción de RN-21, así que es aceptable. Si el Dueño quiere
   trazabilidad de quién marcó `RECHAZADO`, habría que sumarla.
2. `backend/internal/fiscal/adaptadores/http/comprobantes.go:56` (`GET ?venta_id=`) no valida que la venta exista.
   Devuelve lista vacía. No filtra nada y no es explotable; solo informativo.
3. `backend/internal/pos/adaptadores/fiscal/adaptador.go:62` usa `c.TipoCbte != 11` fijo. Si se suman otros tipos,
   fallará "sin CAE" para un comprobante que sí tiene CAE. Es de mantenimiento, no de seguridad.

## Verificado sin hallazgos
- Secretos: la API no devuelve certificado, clave, TA, `request_xml` ni `response_xml`. `comprobanteSalida` es un
  conjunto cerrado de campos.
- Sesión: todas las rutas nuevas están bajo `/api/`, que pasa por `sesion.Exigir` (`main.go:483`). Solo
  `GET /sesion` y `POST emparejar` son públicas.
- Pertenencia venta↔comprobante: `ComprobanteImprimible` compara `c.VentaID != ventaID` y devuelve `ErrNoExiste`
  tanto si no existe como si es de otra venta, sin filtrar la diferencia. También exige CAE. La validación corre
  dentro de la misma transacción que la auditoría y el evento.
- ids: se parsean con `ParseInt` y se rechazan los `<= 0`. El JSON de entrega se valida con
  `ValidarEntregaManual`. `IMPRESO` no entra por la API.
- Auditoría `TICKET_REIMPRESO` sin PIN: es coherente con la reimpresión existente de `P` y Alt+T, que ya era sin
  PIN. Deja rastro con usuario, dispositivo y `comprobante_id` en el detalle, en la misma transacción. Aceptable.
  Hay que confirmar que RN-21 siga sin exigir PIN para esa acción.
- Logs: el diff no agrega logs con datos del comprobante ni del receptor. `manejadores.go` loguea solo ids, tipo
  e intento.
- Red: no hay cambios de binding. Sigue en `127.0.0.1` con `ProtegerOrigen`.
