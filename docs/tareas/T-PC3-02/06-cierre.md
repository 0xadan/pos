# Cierre — T-PC3-02

## Qué se hizo
- Cliente WSFEv1 (SOAP 1.1 con `net/http` y `encoding/xml`) con `FECompUltimoAutorizado`, `FECAESolicitar`, `FECompConsultar` y `FEParamGetCondicionIvaReceptor`, en `fiscal/adaptadores/wsfe/`.
- Dominio: `SolicitudCAE`, `NuevaFacturaC`, `Validar` (Concepto 1, DocTipo en {99,96,80,86}, `CondicionIVAReceptorId` 5 por defecto), `FechaCbte` en America/Argentina/Buenos_Aires, `EsRechazoSeguro` (lista cerrada) y `RechazoARCA`.
- Incierto por defecto; `R` con respuesta que corresponde siempre es rechazo; 601 no invalida el TA; 600 renueva de forma conservadora.
- Falso (`falso/wsfe.go`) con numeración, condición IVA, CAE determinista y perillas de falla; servicio (`servicio/wsfe.go`) con el TA y el punto de venta del CUIT.
- Pruebas: CP-23 con `httptest` y el falso; sin llamadas a ARCA. `make test` (65 paquetes Go + 1708 Vitest) y `make lint` en verde (ver 05-verificacion.md).
- ADR 0038, CLAUDE.md (Stack y Red) regenerado, CHANGELOG.

## Qué quedó fuera
- Cola por CUIT + PV, número guardado antes de enviar y `FECompConsultar` antes de reintentar: T-PC3-03 (CP-24, RN-10).
- Cableado de `ConWSFE` en `cmd/server/main.go`: T-PC3-03, cuando haya consumidor.
- Política de facturación por pago y tecla `C`: T-PC3-04.
- Mensaje fijo para `RechazoARCA.Error()` (hoy incluye texto de ARCA) y `http.Client` reutilizable: T-PC3-03.
- `RequestXML` y `ResponseXML` que no viajan en rechazo ni en incierto: T-PC3-03.

## Entrada de CHANGELOG
```markdown
- T-PC3-02: el POS ya sabe hablar con ARCA para facturar (en modo de prueba, homologación): pide el número de la próxima factura, pide el CAE y consulta si una factura ya quedó autorizada. Todavía **no factura en la caja**; eso llega en las próximas tareas.
```

## Mensaje de commit propuesto
```text
T-PC3-02: cliente WSFEv1 en homologación
```

## Pasos [Persona]
- **CP-23 real contra homologación** → T-PC3-10. El Dueño corre la prueba con los certificados de homologación de su CUIT; los certificados no entran al repositorio. Confirma en esa corrida:
  - Id 5 y 6 de `FEParamGetCondicionIvaReceptor` (hoy sin verificar; ADR 0038).
  - Código 10245 y su texto (el falso lo simula).
  - Riesgo `alreadyAuthenticated` y el orden de los elementos del XML.
- Sin otros pasos: ninguna prueba de esta tarea toca ARCA real.

## Desvíos
- `ConWSFE` no se cablea en `cmd/server/main.go` (lo cablea T-PC3-03).
- `adaptadores/wsfe/cliente.go` fusiona XML, respuesta y filtro (el plan los separaba).
- `ErrCertificadoGuardadoVencido` vive en `dominio/wsfe_errores.go`.
- En `SolicitarCAE`, el 600 de WSAA devuelve `ErrTARechazado` y no el error de WSAA (se siguió el contrato de §Diseño del plan, no el texto de §Riesgos).
- `TestTACertificadoVencidoNoLlama_RF09` ahora espera `ErrCertificadoGuardadoVencido` (menor 409 de T-PC3-01).

## Aprobación
- Dueño aprobó: Dueño delegado (autónomo, 2026-12-11) · Commit: ver git log
