# Revisión — T-PC4-07 (1 ronda)

Revisores: alcance, dinero, datos, pruebas (9 mutaciones, 8 muertas, 1 equivalente).

Bloqueantes: ninguno. Importantes: 1, corregido.
- IMPORTANTE (alcance): faltaba la entrada en `FRONTEND-PENDIENTE.md` → agregada. El aviso de `W` usa `GET /api/clientes?q=` (trae `antiguedad`), no `ResumenClienteEn`; queda aclarado.
- MENOR (datos): `ObtenerCliente`/`ListarClientes` leen saldo y movimientos en dos consultas del pool; un cobro intermedio puede desfasar un instante la suma de tramos. Aceptado: se corrige solo en la próxima lectura; sin efecto en dinero.
- MENOR (dinero): `dias_deuda` (último movimiento) y `min_dias` (deuda más vieja) difieren; documentado en FRONTEND-PENDIENTE y en el contrato.
- MENOR (pruebas): `DeudaMasViejaDesde` solo la cubre la prueba HTTP. Aceptado.
- CHANGELOG: se completa en F6.
