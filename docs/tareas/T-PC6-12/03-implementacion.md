# Implementación — T-PC6-12

## Tanda A (dominio) — pruebas en rojo
- Pruebas: `backend/internal/shared/diagnostico/chequeos_test.go` (12 de tabla: Impresora, ReglaUdev, Grupos, CUPS, Permisos, Reloj, EspacioYEscritura, RAMYBusqueda, UltimoBackup, UPS, ModoARCA, ParsearUnidad) e `informe_test.go` (6: dos goldens, Codigo, Diagnosticar_OrdenYUnidad, SinUnidad, SinSecretos). Goldens: `testdata/informe_ok.txt`, `testdata/informe_fallas.txt`.
- Esqueletos no-test: `puertos.go` (puertos, tipos, umbrales), `chequeos.go` e `informe.go` (devuelven vacío), y el `Sistema` falso completo en `adaptadores/falso/sistema.go`.
- Rojo: las 18 pruebas fallan por aserción (etiqueta/marca/detalle vacíos, texto "" distinto del golden). Compila y no hay panics.
- Decisiones de formato que fija el golden: marcas `✅ OK␣␣␣␣␣`, `❌ FALLA␣␣`, `⚠ AVISO␣␣`; resumen `Resultado: N OK, N fallas|falla, N avisos|aviso.` (0 y 2+ en plural) sin línea en blanco; `· sin unidad pos.service` después del usuario del servicio; hora en Buenos Aires (UTC−3 fijo).
- Puerto ampliado respecto del plan: `Sistema.UIDDe(usuario)` (para comparar dueños de carpetas).
- Pendiente: `adaptadores/linux/sistema_test.go` y las de `cmd/server` (tanda B).
