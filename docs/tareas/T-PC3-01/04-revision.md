# Revisión F4 — T-PC3-01 (ronda 1, 2026-12-11)

Revisores: alcance, fiscal, seguridad, datos, pruebas (mutación: 10 probadas, 2 sobrevivieron). 0 bloqueantes.

| # | Sev. | Origen | Hallazgo | Estado |
| :--- | :--- | :--- | :--- | :--- |
| 1 | IMPORTANTE | fiscal | TA en memoria por CUIT sin servicio: otro servicio pisaría el de wsfe (`servicio/ta.go`) | corregido (ronda 1) |
| 2 | IMPORTANTE | datos | Carrera: `GuardarTA` puede dejar TA con huella del certificado anterior; `GuardarCertificado` no limpia `ta_cifrado` | corregido (ronda 1) |
| 3 | IMPORTANTE | pruebas | Falta caso `NotAfter == ahora`; el `sort` del DER de atributos no se ejercita | corregido (ronda 1) |
| 4 | IMPORTANTE | alcance/seguridad | Falta ADR 0037, CLAUDE.md (WSAA, `POS_ARCA`, Red) y CHANGELOG | F6 (pendiente a propósito) |
| 5 | MENOR | seguridad | Validar par antes del PIN | corregido (ronda 1) |
| 6 | MENOR | fiscal | NotBefore futuro; `coe.notAuthorized` sin mensaje; fallo al leer TA no se recupera; cert vencido consulta a ARCA; errores de FirmarCMS → 500 | corregido (ronda 1) |
| 7 | MENOR | datos/seguridad | typeof punto_venta; `updated_at` en cada TA; huella en claro; Token/Sign como string; sin `activo=1` en UPDATE | sin cambio (anotado) |
| 8 | MENOR | alcance | Nota ESTADO `InvalidarTA`; `03-implementacion.md` sin tanda 4 | F6 |
