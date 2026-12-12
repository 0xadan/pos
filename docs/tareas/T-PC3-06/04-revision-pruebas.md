# Revisión de pruebas — T-PC3-06 (revisor-pruebas)

Mutación a mano en worktree temporal (ya borrado). Mutaciones: 37 probadas (4 equivalentes o inválidas descartadas), 7 sobrevivieron, 2 de ellas equivalentes. Mutaciones vivas reales: 5.

## Hallazgos

### IMPORTANTE
1. **Espera del CAE sin el caso "facturación sin procesar y sin comprobantes todavía"** (`backend/internal/hardware/servicio/manejadores.go:~373`, `sinResolver`). Mutaciones E7 (sacar `!fv.Resuelta`) y E6 (sacar `fv.Pendientes > 0`) sobreviven: las pruebas siempre usan `Resuelta:false, Pendientes:1` juntos. Falta `{Resuelta:false, Pendientes:0}` (evento de facturación aún no corrido, comprobante aún no creado: la espera tiene que seguir y, vencida, salir con "Comprobante en trámite") y `{Resuelta:true, Pendientes:1}`. Sin eso, un ticket podría salir sin leyenda ni espera antes de que exista el comprobante. Tocar en `manejadores_factura_test.go` (TestManejadorEsperaCAE_*).
2. **QR: fecha en Buenos Aires sin discriminar** (`backend/internal/fiscal/dominio/qr.go:~33`, `.In(zonaBuenosAires())`). Mutación Q1 sobrevive. `TestURLQR_FechaBuenosAires` (`qr_test.go:108`) usa 12:00 UTC, que da el mismo día en BA. Usar una hora que cruce día (ej. 2026-12-31 01:30 UTC, esperado `2026-12-30`). Es dato fiscal del QR.
3. **Borde igual de la espera** (`manejadores.go`, `ahora.Before(limite)`). Mutación E8 (`<=`) sobrevive: ninguna prueba fija qué pasa con `ahora == espera_cae_hasta`. Agregar caso con el reloj exactamente en 10 s (debe imprimir ya, con leyenda).

### MENOR
4. `URLQR` acepta `codAut` 0 (Q3, `qr.go:~36`, `cae <= 0`): falta caso CAE "0" que devuelva `ErrQRIncompleto`.
5. `urlWhatsAppFactura` no recorta la razón social (W2, `frontend/src/lib/whatsapp.ts:~114`): falta caso con espacios.
6. `TestManejadorEsperaCAE_NoPasaLaVentana` (`manejadores_factura_test.go:~323`) solo comprueba que el reloj no pase de 122 s; no fija cuándo se descarta ni el aviso. Débil, pero E4/E12 (tope de 10 s) sí mueren por otras pruebas.
7. `FacturasDeVenta` con `evID=0` en reimpresión (E3) no se verifica en el manejador: el falso lo ignora. Cubierto en parte por `fuente_test.go` (Resuelta si evento 0); agregar assert de `eventoIDs == [0]` en `ReimpresionPNoPisa`.

### Equivalentes (sin acción)
- E5 (quitar el clamp a `vence`): inalcanzable, el manejador ya descarta con `ahora >= vence` antes y el tope de 10 s manda.
- W3 (quitar `exigirEnteroSeguro`): `formatearPantalla` ya valida.

## Lo que sí murió (28)
Trigger 0023 (ambas cláusulas: T1, T2), `URLQR` importe/doc receptor (Q4, Q5), `MarcarImpresos` sin pisar (M1, M2, M3, M4), espera del CAE: ConError (iv), Reimpresion, tope de 10 s, `SeguirEn`, leyenda en trámite, marca en reentrega (E1, E2, E4, E9, E10, E11, E12); plazo 8 s y sus tres variantes (P1-P3), `EsperaCAE` 10 s y política (P4, P5); reimpresión: pertenencia/CAE, auditoría con `comprobante_id`, payload, `DesdeConsulta` (R1-R4); WhatsApp: relleno y fechas (W1, W4, W5).

## Checklist
- Valores exactos, golden y centavos: bien.
- Casos i-iv de la enmienda 3: i, ii, iv cubiertos; iii (ventana) débil (hallazgo 6); el caso de sinResolver (hallazgo 1) falta.
- Transiciones inválidas / entrega sin CAE: cubiertas (trigger y API).
- Reloj falso: sin `time.Now()` ni `Sleep` en lo nuevo.
- No vi `t.Skip` nuevos.

Mutaciones: 37 probadas, 7 sobrevivieron: E7/E6 `manejadores.go` (`sinResolver`), Q1 `qr.go` (zona BA), E8 `manejadores.go` (borde de espera), Q3 `qr.go` (`cae<=0`), W2 `whatsapp.ts` (trim). Equivalentes: E5, W3. (E3 contado como menor.)
