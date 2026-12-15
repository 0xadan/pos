
## Tandas 1 a 3 (backend-dev)
Hecho, con pruebas primero (RN-24, RF-82, CP-52):
- **T1:** `migrations/0045_asistente.sql` (3 tablas de solo agregado con triggers `_sin_update/_sin_delete/_sin_reemplazo`, CHECK de rol/estado/numero 1–6, herramienta ≤ 64, `argumentos_json` ≤ 2048) + `migrations/asistente_test.go`; `esquema_test.go` suma las 3 tablas. Flag `asistente_enabled` (false, PC-5, `AplicaReinicio`) en `shared/flags` y `config/features.json`. `config/ia.json` con `asistente {cupo_diario: 30}` (1–200, sin `enviar_costos`) y `Config.CupoDiario` en `compras_ia/servicio/config.go`.
- **T2:** `compras_ia/dominio/{asistente,argumentos,catalogo_asistente}.go` (puertos `Conversador` y `Herramienta`, `MaxPasos=6`, `Plazo=90s`, validador estricto, catálogo solo `LECTURA`); falso `adaptadores/falso/conversador.go` (prioridad Error > Responder > Guion > palabras clave; cuenta y guarda pedidos; «subí 10% el aceite» sin funciones).
- **T3:** `compras_ia/adaptadores/herramientas/` con las 11 funciones, interfaces angostas solo de lectura y DTO de lista blanca. Pruebas: `TestHerramientas_ListaBlanca`, `_SoloMetodosDeLectura`, `_MasVendidosDesdeRentabilidad`, `_VentasSinFiado`, `_Rentabilidad`, `_ComprasResumen`, `_CompararCostos`, `_RangoInvalido`, `_Declaraciones`.

Desvíos / decisiones menores:
1. `asistente_enabled` es **opcional al cargar** (si falta vale `false`), igual que `fiado_plazo_dias`: un `features.json` ya instalado no corta el arranque.
2. `Herramienta` es interfaz con `Declaracion()` y `Ejecutar` (sin `UsaCostos`, por el ajuste 1); la clase la valida `NuevoCatalogoAsistente`.
3. `productos_mas_vendidos` ordena por **monto** (Rentabilidad ordena por ganancia neta); las filas sin `ProductoID` se juntan en una sola «Sin producto / varios» (solo monto, sin cantidad).
4. `rentabilidad` no manda la cuenta corriente ni los avisos de comisión; `ventas_resumen` no manda productos.
5. `cobros_recibidos` lee hasta 500 cobros del servicio y filtra por día local en la herramienta (el servicio no filtra por fecha).
6. `asistente_mensaje.texto` tiene CHECK 1–20000 letras (el servicio acota pedido a 1000 y respuesta a 4000).
7. Las herramientas dependen de servicios que exigen dispositivo en el `ctx` (`pos/servicio`): el servicio del asistente tiene que pasar el `ctx` de la petición (tandas 4 y 6).
