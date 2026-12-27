# Recorrido de flujos (Fase 2, frontend)

Fecha: 2026-12-26. Árbol: rama `frontend/desde-cero`, con los cambios sin commitear.

**Cómo se hizo.** Backend propio en `127.0.0.1:7391`, compilado desde una copia del árbol fuera del repo, con datos temporales y todo falso (Mercado Pago, ARCA, códigos, Drive, IA, impresora). Playwright a 1366×768. Lector simulado con ráfagas de 5 ms. No se corrieron las suites. Los procesos propios se cerraron y los puertos quedaron libres.

**Resumen.** No encontré forma de cobrar dos veces, de dar por cobrado un pago digital sin aprobación ni de perder un ticket. Hay 2 hallazgos medios y 4 bajos. Las capturas están en `docs/auditoria/frontend/capturas/`.

## Hallazgos

### FLU-01. La venta fiada se anuncia como «Venta N cobrada»
- Gravedad: Medio
- Pantalla y archivos: caja, tarjeta de la última venta. `frontend/src/lib/ultimaVenta.ts:35-36`, `frontend/src/lib/cobroQR.ts:557-559`.
- Regla: el fiado no es plata que entró (RF-21). La pantalla no debe mostrar cobrado lo que no se cobró.
- Pasos: 1) Escanear un producto. 2) `Espacio`, `Alt+5`. 3) `W`, escribir «mar», `Enter`. 4) `Enter`.
- Se esperaba: que diga que quedó anotado en la cuenta de María Gómez.
- Pasó: «Venta 20 cobrada · $7.200 · Total $7.200». No nombra el fiado ni al cliente. Reproducido dos veces (ventas 11 y 20).
- Evidencia: `capturas/flu-fiado-dice-cobrada.png`.
- Arreglo sugerido: un rótulo propio para las ventas con fiado, con el nombre y lo que queda debiendo. No lo comparé con el lienzo.
- Esfuerzo: S

### FLU-02. Avisa «factura trabada hace más de 24 h» por una Nota de Crédito rechazada hacía minutos
- Gravedad: Medio (el origen está en el backend; se ve en Hoy y en los avisos)
- Archivos: `backend/internal/fiscal/servicio/contingencia.go:296` (toda rechazada queda con `Alerta = true`), `backend/internal/fiscal/servicio/salud.go:16-25` (cuenta las alertas como «24 h o más»), `backend/cmd/server/salud.go:169`, `backend/internal/contabilidad/dominio/salud.go:232-241` (el texto).
- Pasos: 1) Tener una NC rechazada. 2) Abrir Hoy o mirar `GET /api/salud/avisos`.
- Se esperaba: solo «1 factura rechazada por ARCA».
- Pasó: además, «Hay 1 factura trabada hace más de 24 h.» El comprobante se había creado 3 minutos antes. Aparece dos veces en «Hay que resolver».
- Evidencia: `capturas/flu-trabada-24h.png`; respuesta de la API y la cadena de código de arriba. El rechazo en sí lo dio el ARCA falso después de reiniciar el backend; el error del aviso no depende de eso.
- Arreglo sugerido: contar para ese aviso solo lo que de verdad lleva 24 h sin CAE.
- Esfuerzo: S

### FLU-03. En un cobro mixto, el resumen solo nombra el efectivo
- Gravedad: Bajo
- Archivos: `frontend/src/lib/ultimaVenta.ts:43-47`.
- Pasos: ticket de $5.700; `Espacio`, escribir 2000, `Enter`, tocar Transferencia, confirmar.
- Se esperaba: efectivo y transferencia, cada uno con su monto.
- Pasó: «Total $5.700 · pagó $2.000 en efectivo». Parece que faltara plata. Dos veces (ventas 4 y 21).
- Evidencia: `capturas/flu-mixto-solo-efectivo.png`, `flu-mixto-solo-efectivo-1.png`.
- Esfuerzo: S

### FLU-04. «Sin conexión con el sistema.» queda en el cobro después de volver la conexión
- Gravedad: Bajo
- Archivos: `frontend/src/components/ModalCobro.svelte:1552` (aviso `cobro-error`); texto en `frontend/src/lib/api.ts:5`.
- Pasos: 1) Abrir el cobro con QR. 2) Apagar el backend y tocar «Cobrar con QR» (o «Cancelar el cobro» con la espera abierta). 3) Volver a prenderlo y esperar.
- Se esperaba: que el cartel se vaya cuando el indicador vuelve a «conectado».
- Pasó: el indicador dice conectado y el cartel rojo sigue. Dos veces.
- Evidencia: `capturas/flu-sin-conexion-pegado.png`.
- Esfuerzo: S

### FLU-05. Facturas muestra «DNI 0 · Consumidor final»
- Gravedad: Bajo
- Archivos: `frontend/src/lib/pendientes.ts:256-257` (el tipo 99 cae en «DNI»), `frontend/src/views/FacturacionPendiente.svelte:447`.
- Pasos: con una factura a Consumidor Final en trámite, ir a Facturas y elegirla.
- Se esperaba: «Consumidor final», sin documento.
- Pasó: «DNI 0 · Consumidor final». «Copiar los datos», para el contador, arma el mismo texto (`pendientes.ts:265`).
- Evidencia: `capturas/flu-dni-0-consumidor-final.png`.
- Esfuerzo: S

### FLU-06. No se ve si ARCA está en prueba o en producción cuando el certificado está por vencer
- Gravedad: Bajo
- Archivos: `frontend/src/components/configuracion/CuitFicha.svelte:267` (el entorno está como `sr-only`); el cartel visible solo sale en la rama sin avisos (`:298-307`).
- Regla: que se vea claro el entorno (prompt de auditoría, sección 5, punto 9).
- Pasos: Configuración › Facturación y tope, con un certificado que vence en 29 días.
- Pasó: «Conexión con ARCA» no dice «Modo prueba» ni «Producción». Diagnóstico sí muestra el estado de ARCA.
- Evidencia: `capturas/flu-arca-sin-entorno.png`.
- Esfuerzo: S

## Los 22 flujos

B = bien. «—» = no lo probé por ese medio.

| # | Flujo | Teclado | Mouse | Lector | Qué quedó sin probar |
|---|---|---|---|---|---|
| 1 | Turno y ticket | B | B | B | Referencia (`B`), producto rápido |
| 2 | Modos de teclado | B | B | B | Sonido de error (no lo medí) |
| 3 | En espera y seña | B | B | B | Descartar |
| 4 | Cobro | FLU-01, FLU-03 | B | B | Cuotas 3/6, mixto de tres |
| 5 | Validaciones | B | B | — | Rubro no habilitado, un peso antes y después del tope (probé justo en el tope y mal el documento) |
| 6 | Estados del falso | B, FLU-04 | B | B | Dos transferencias iguales, 429 |
| 7 | Facturas | B (`C`, `Alt+P`, `Alt+T`) | B | — | Facturar de nuevo un pago |
| 8 | Devoluciones | B (anular entera) | B | — | Parcial; envase y seña solo hasta la ventana |
| 9 | Movimientos | B (`R`, `Alt+I`, `G`) | B | — | Pago a proveedor (solo abrir `Y`) |
| 10 | Cliente y cobro de cuenta | B | B (anular, deuda inicial: solo las ventanas) | — | Vencido, transferencia en espera, saldo a favor |
| 11 | Cierre X y Z | B | B | — | Lotes y cobros recibidos en el Z. El efectivo esperado dio bien |
| 12 | Dueño y Cajero | B | B | B | Permisos sueltos del cajero |
| 13 | Sin conexión | FLU-04 | FLU-04 | — | Sin internet real (los falsos no usan red). Con el backend caído: avisa y al volver retoma |
| 14 | Productos | — | B (alta) | B (llena el código) | Aumento, stock, mermas, importar, PLU, fotos |
| 15 | Ofertas | — | B (precio, en la caja) | B | Combo, por kilo, grupo, carteles |
| 16 | Etiquetas | B (`Alt+E`) | B (imprimir cola) | — | Modelos propios |
| 17 | Compras | — | abre | — | Boleta, listas, reposición, agenda |
| 18 | Clientes | — | B (ficha, cuenta, ventanas de anular y deuda inicial) | — | Vencidos, alta y edición |
| 19 | Cobros y facturación | — | FLU-05 | — | No hubo cobros recibidos ni lotes; no destrabé ni reenvié |
| 20 | Hoy e Informes | B (`Alt+Z`) | FLU-02 | — | Panel de control |
| 21 | Configuración | — | FLU-06 | — | Solo miré las secciones; no guardé cambios ni conecté Drive |
| 22 | Asistente y visor | — | visor B | B (visor) | Asistente: sin clave. Emparejar: solo al entrar |

## Revisado y bien
- Doble `Enter` en efectivo, QR, Point, transferencia, retiro, cobro de cuenta y devolución: un solo pedido. Doble clic en Cobrar y en Cerrar el turno: uno solo.
- Lector con el cobro, el pesable o la cancelación abiertos: no agrega nada. Con el foco en botones, pestañas o el menú: agrega al ticket.
- QR: esperando, vencido, sin respuesta, «cargar a mano» y recarga a mitad. Point: aprobado, rechazado, sin respuesta que termina aprobado, recarga a mitad.
- Transferencia automática: confirmar, y «Atender a otro» (`F3`).
- Cupón repetido en tarjeta a mano: «Ese cupón ya se usó en la venta 10».
- Tope de RN-09 justo en el borde: pide documento; CUIT y DNI mal se rechazan con mensaje claro.
- El Cierre Z no cierra con `Enter`, avisa el ticket en espera y la factura rechazada, y la cuenta del efectivo coincide.
- Cajero: pide PIN para descuento y cajón; no ve Hoy ni Configuración; en Productos se le explica qué puede hacer.
- No deja que un renglón quitado deje el ticket en $0 con un descuento puesto.

## Sospechas sin comprobar
- Después de reiniciar el backend, las facturas nuevas quedaron «En trámite» sin ningún intento, reprogramadas cada 30 s, sin error guardado ni registro. Lo más probable es que sea el ARCA falso, que pierde su memoria al reiniciar. Conviene que lo mire quien audita el backend: con un problema real, la pantalla solo diría «esperando a ARCA».
- `Alt+S` en la caja, con el control de stock apagado, no mostró nada visible. No verifiqué si es lo que corresponde.

## Para otros
- Backend, pagos: con un cobro sin resolver, `POST /api/cuentas-cobro/{id}/mp/quitar` da 409, pero `POST /api/cuentas-cobro/{id}/baja` de la misma cuenta dio 200. Visto una vez (cuenta QR con Mercado Pago sin respuesta).
- Backend, fiscal: `contingencia.go:247` usa `!dominio.MasDe24h` para la alerta de los omitidos; parece al revés. No lo comprobé.

## Observaciones (sin regla escrita)
- El descuento en % queda como importe fijo: si después se agregan o quitan productos, no se recalcula y el renglón no dice el %.
- `Esc` en el cobro descarta el efectivo parcial ya cargado, sin avisar.
- `Esc` durante la espera del QR cancela el cobro con una sola tecla.
- En `Alt+W` la lista de deudores no se recorre con flechas: hay que escribir o usar el mouse.

## No revisado
Lo de la última columna de la tabla. Tampoco medí tiempos (RNF-01) ni comparé pantalla por pantalla con el lienzo.
