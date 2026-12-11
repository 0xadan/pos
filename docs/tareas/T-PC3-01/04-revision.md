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

## Ronda 2 (revisor-fiscal + datos)
Hallazgos 1, 2, 3, 5 y 6 verificados bien corregidos. 0 bloqueantes, 0 importantes. Menores nuevos, sin cambio (anotados para T-PC3-02): TA de respaldo en memoria sin comparar huella tras reemplazar el certificado con ARCA caída; un error de lectura SQL de `LeerTA` se toma como TA ilegible; `ErrCertificadoVencido` en `ObtenerTA` sale como 400 `datos_invalidos` (mejor 409 propio).

## Mutantes (revisor-pruebas): resueltos
Los 2 sobrevivientes eran `certificado.go:56` (`NotAfter == ahora`) y el `sort.Slice` del DER en `wsaa/cms.go`. Ambos se mataron en la ronda 1 con las pruebas nuevas del hallazgo 3 (`certificado_test.go`, `cms_test.go`; el dev-backend verificó que sacar el `sort` hace fallar la prueba). La mutación 9 no aplicó (equivalente: `DEK-Info` solo ya rechaza). Quedan sin cambio los menores de pruebas (error exacto en `TestFirmaCMS_Rechazos`, residuo `_ = dominio.ErrNoEsPEM`).
