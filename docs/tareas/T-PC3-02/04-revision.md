# Revisión — T-PC3-02

Diff revisado: `378b59d..` (árbol de trabajo, rama `tarea/T-PC3-02`)
Revisores: revisor-alcance, revisor-fiscal, revisor-pruebas, revisor-seguridad · Ronda: 2

## Ronda 1

### Alcance (revisor-alcance)
- ADR, CHANGELOG y CLAUDE.md eran de F6, no de F4. Se hacen en F6 (no es hallazgo).
- `ConWSFE` no se cablea en `cmd/server/main.go`: **desvío aceptado**. Lo cablea T-PC3-03, cuando haya consumidor.

### Fiscal (revisor-fiscal): 4 importantes, corregidos
1. `R` con respuesta que corresponde al pedido: siempre `RechazoARCA`, aunque el código no esté en la lista cerrada. La lista solo vale para `Errors` sin detalle. Decisión del orquestador.
2. `Errors` junto con `FeDetResp`: incierto (antes podía leerse como rechazo).
3. Detalle `A` contradictorio (cabecera distinta del detalle, `CAEFchVto` inválido como 20261345): incierto.
4. Respuesta ajena al pedido (`UltimoAutorizado` con PtoVta/CbteTipo distintos, `ConsultarComprobante` con CbteDesde/CbteHasta distintos): no se usa.

### Pruebas (revisor-pruebas): 6 mutantes vivos, corregidos
Pruebas nuevas: R 99999; Errors + detalle A; cabecera distinta del detalle; CAEFchVto 20261345; UltimoAutorizado con PtoVta/CbteTipo ajenos; ConsultarComprobante con CbteDesde/CbteHasta ajenos.

### Seguridad (revisor-seguridad): aprobado con 3 menores, diferidos (ver abajo)

## Ronda 2

- revisor-fiscal: **aprobado**.
- revisor-pruebas: **aprobado**. Las 7 mutaciones que quedaban vivas ahora mueren.
- Menor: el comentario de `FechaCbte` decía "UTC-3 fijo" y no coincidía con el código (zona America/Argentina/Buenos_Aires con respaldo UTC-3). **Corregido** (diff de una línea en `dominio/wsfe.go`).

## Menores diferidos

- `RechazoARCA.Error()` incluye texto de ARCA. Al conectar la API, mostrar un mensaje fijo.
- `http.Client` nuevo por llamada. Reusar un cliente al cablear (T-PC3-03).
- `RequestXML` y `ResponseXML` no viajan en rechazo ni en incierto. Lo toma T-PC3-03 al persistir.

## Veredictos
- revisor-alcance: APROBADO (con el desvío de `ConWSFE`, aceptado)
- revisor-fiscal: APROBADO (ronda 2)
- revisor-pruebas: APROBADO (ronda 2)
- revisor-seguridad: APROBADO con 3 menores diferidos

## Resultado
Sin BLOQUEANTE ni IMPORTANTE abiertos. Pasa a F5 (verificador).
