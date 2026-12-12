# Implementación — T-PC3-08

- Tanda 1 dominio (rojo → verde): `contingencia.go` (`MasDe24h`, `CbteVencido`, `DecidirDestrabe` con tabla de 7 filas + conflicto + 10 min), `rechazo.go` (`Enmascarar`, `MotivosRechazo`), `Omitidos` en `politica.go`. Reutiliza `DecidirTrasConsulta`/`MismoContenido`.
- Tanda 2 backend (rojo → verde): migración 0027 (índice parcial), `servicio/contingencia.go` (Pendientes, ReceptorCompleto, Reenviar, Descartar, Destrabar bajo el candado de la serie), `Emitir` con límite de 5 días (`ErrVencido` → cierre `VENCIDO`), cierre `omitido_receptor`, `LeerNC` sin `Descartado`, 5 rutas HTTP, `fuente.go` ignora `omitido_receptor`, WSFE falso rechaza DocNro 11111111, RN-21 con 3 acciones auditadas.
- Tanda 3 frontend: `pendientes*.ts`, store, vista `#/facturacion-pendiente`, indicador en la caja, botón en `Alt+T`, modales (motivo, receptor, conflicto), aviso del PV. Vitest 1892 verdes; e2e `facturacion-pendiente.spec.ts` 3/3.
- Desvíos: `CbteVencido` en vez de `Vencido` (choca con `EstadoCert`); `EsperaLiberar` (10 min) y `ErrNCSuperaSaldo` (`nc_supera_saldo`) y `nc_sin_correccion` agregados; códigos HTTP en minúscula; `arca`/`propio` dentro de `error`; se corrigió un test (`TestFacturacionOmitidoCierre_…` drenaje) y la spec e2e usa $10.000.000 (tope RN-09) y no asevera el texto de ARCA (el falso no manda XML).
- `manejadores.go` de hardware no necesitó cambios.
