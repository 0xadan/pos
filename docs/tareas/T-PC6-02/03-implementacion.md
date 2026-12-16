# Implementación — T-PC6-02 Lista de reposición y pedidos al proveedor (F3)

Modo backend. Empezó Antigravity (carril c3, F0–F2 y la mayor parte de F3) y la terminó Claude (carril c3) tras un corte por cupo.

## Pruebas (escritas antes o junto al código)
| Tanda | Prueba | Archivo |
| :-: | :--- | :--- |
| 1 | `TestNormalizarTelefonoAR_ParidadYCP70`, `TestEnlace_TextoEncodedYSinTelefono` (vectores en `testdata/telefonos.json`) | `backend/internal/shared/whatsapp/whatsapp_test.go` |
| 1 | `TestPedidoProveedor_Validaciones`, `TestPedidoProveedor_TextoWhatsApp` | `backend/internal/catalogo/dominio/reposicion_test.go` |
| 1 | `TestEsquema_TablasStrict` (suma las dos tablas), `TestMigracion0046_ChecksEInmutabilidad` | `backend/migrations/` |
| 2 | `TestReposicionSQLite_RotacionYPacks`, `TestPedidosSQLite_CicloBorradorYEnviado` | `backend/internal/catalogo/adaptadores/sqlite/reposicion_test.go` |
| 2 | `TestHTTP_ReposicionYPedidos_HU14_CP70`, `TestHTTP_Cajero403_ReposicionYPedidos` | `backend/internal/catalogo/adaptadores/http/reposicion_test.go` |
| 2 | prueba de `Vedadas` y `Permitidas` de las 7 rutas | `backend/internal/shared/permisos/permisos_test.go` |

## Desvíos y precisiones respecto del plan
- **Tope de cantidad:** 999.999.999 milésimas (lo que dice «Ajustes por el abogado del diablo»; la tabla de Diseño todavía decía 9.999.999 y quedó superada).
- **ADR:** número reservado 0064 (`docs/decisiones/0064-reposicion-pedidos-proveedor.md`). Un segundo pedido de reserva dio 0065 por error; queda sin usar y se libera al integrar.
- **`url_whatsapp` en `BORRADOR`:** se informa también en el borrador cuando el teléfono es válido (el contrato del objeto `Pedido` lo dice así); la prueba HTTP lo comprueba.
- **Prueba SQLite de rotación:** al retomar tenía dos expectativas mal armadas (orden por nombre en el empate y el pack de la última compra); se corrigieron las expectativas, no el código, que hace lo que dice el plan.
- `ListarPedidos` y la vista no informan costos desde `ENVIADO` (inmutabilidad acordada en la Parada 1).
