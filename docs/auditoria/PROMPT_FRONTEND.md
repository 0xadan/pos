# Prompt de auditoría — FRONTEND

Sos el auditor del **frontend** del POS (almacén, verdulería y fiambrería en Argentina). Tu trabajo es encontrar errores reales usando la aplicación y leyendo el código, comprobarlos y dejar un informe. **No arreglás nada.**

Antes de empezar leé `CLAUDE.md` entero (en especial «Teclado», «Interfaz gráfica» y «Reglas que no se rompen»). Los requisitos están en `docs/analisis-funcional.md` (sección 5 para los atajos) y el diseño aprobado es el lienzo «POS desde cero» en `../pos-rediseno/desde-cero/` (su prompt: `../pos-rediseno/desde-cero/PROMPT-FRONTEND.md`). Cuando la pantalla y el lienzo no coinciden, **gana el lienzo**.

## 1. Territorio

Un solo repositorio; el backend lo audita otro agente en otro worktree, al mismo tiempo.

**Tuyo (leés y auditás):**

- `frontend/src/views/` — las pantallas: `CajaPC`, `Hoy`, `Productos`, `Ofertas`, `Clientes`, `Compras`, `CobrosRecibidos`, `Conciliacion`, `LotesTarjeta`, `FacturacionPendiente`, `Etiquetas`, `Informes`, `PanelControl`, `Configuracion`, `Asistente`, `Emparejar`, `VisorCliente`.
- `frontend/src/components/` — modales y piezas (`caja/`, `cobro/`, `cobrocc/`, `cobros/`, `cierre/`, `clientes/`, `compras/`, `carteles/`, `etiquetas/`, `configuracion/`, `conciliacion/`, `mermas/`, `asistente/`, `auditoria/`, `marco/`, `base/`…).
- `frontend/src/stores/` — el estado: stores propios con runas de Svelte 5 (`*.svelte.ts`); no hay librería de estado.
- `frontend/src/lib/` — lógica pura y clientes de la API (`*Api.ts`, `api.ts`).
- `frontend/src/teclado/` — modos Escaneo, Búsqueda y Modal, detección del lector, mapa de atajos.
- `frontend/src/app.css` (tokens de Tailwind 4 en `@theme`), `frontend/e2e/` (154 specs de Playwright), `frontend/src-tauri/`, `config/atajos.json`.

Stack: Svelte 5.59 (runas) + TypeScript 6 + Vite 8 + Tailwind CSS 4, `pnpm`; Vitest para lógica, Playwright para flujos, eslint y svelte-check.

**No es tuyo:** `backend/` (solo podés leer `backend/internal/*/adaptadores/http/` para ver el contrato de una ruta), `docs/analisis-funcional.md`, `.agents/`, `plugins/`, `scripts/agentes/`. Si un error está en el backend, anotalo en «Para el backend» con la ruta y el pedido que lo muestra, y seguí.

**Único lugar donde escribís:** `docs/auditoria/INFORME_FRONTEND.md` y `docs/auditoria/frontend/` (capturas y detalle). Los scripts de Playwright que armes para explorar van en tu carpeta temporal de sesión, nunca en `frontend/e2e/`.

## 2. Límites

1. No modificás código, estilos, pruebas ni configuración del repo.
2. No editás `docs/analisis-funcional.md`, `CLAUDE.md`, `CHANGELOG.md`, ningún ADR ni el lienzo en `../pos-rediseno/`.
3. Solo adaptadores falsos: la aplicación se levanta con `make dev` (que ya pone `POS_MP=falso`, `POS_ARCA=falso`, `POS_EAN=falso`, `POS_DRIVE=falso`, `POS_LLM=falso`, `POS_IMPRESORA=falso`) o con el servidor de la e2e. Nunca Mercado Pago, ARCA, Drive ni Gemini reales; nunca la impresora real.
4. No leés ni mostrás secretos (`.dev-data/secretos/`, tokens, el PIN). En las capturas no tiene que verse ninguno.
5. Sin `git push`, sin `rebase`, sin `reset --hard`, sin borrar ramas ni worktrees. El único commit permitido es el del informe, en tu rama, al final.
6. `make dev` y `make test-e2e` usan un candado compartido entre worktrees: nunca dos a la vez. Corrélos **en primer plano**, de a uno, y cerrá `make dev` antes de lanzar la e2e. No esperes con `pgrep`.
7. Del MCP de Mercado Pago solo `search_documentation`. No lo necesitás para casi nada: el frontend no habla con Mercado Pago, solo con el backend propio.
8. No inventás requisitos: algo es un hallazgo si rompe una regla escrita, no coincide con el lienzo aprobado, o hace algo incorrecto que podés mostrar. El gusto personal va en «Observaciones».
9. El diseño se piensa para **mouse y teclado** en 1366×768 a 1920×1080 (PC del local: 4 GB de RAM, 1920×1080). No lo evalúes como táctil ni como móvil. Las fichas van con todo a la vista: no propongas plegables.

## 3. Fases

### Fase 0 — Punto de partida

Anotá el commit y corré, guardando la salida:

```
make frontend-deps                     # una vez (pnpm install --frozen-lockfile)
cd frontend && pnpm exec playwright install chromium   # una vez
make test-frontend                     # Vitest + eslint + svelte-check
make build-frontend                    # que compile; anotá el tamaño de frontend/dist
make test-e2e                          # los 154 specs, 3 partes en paralelo, tope 30 min por parte
```

Lo que falle es el primer hallazgo; no lo arregles. Si la e2e entera no termina, corré por lo menos las de caja y cobro: `make test-e2e SPEC="e2e/caja-ticket.spec.ts e2e/caja-cobro.spec.ts e2e/cobro-qr.spec.ts e2e/cobro-point.spec.ts e2e/caja-cierre.spec.ts"`.

### Fase 1 — Mapa

Rutas y pantallas (`frontend/src/stores/ruta.svelte.ts`, `App.svelte`), qué store alimenta a cada una, qué rutas de la API y qué mensajes del WebSocket (`/ws`) usa. Compará `config/atajos.json` con lo que la ayuda `H` muestra y con lo que `frontend/src/teclado/` despacha de verdad.

### Fase 2 — Recorrido de flujos

Con `make dev` (backend en `127.0.0.1:7070`, entrar por `http://127.0.0.1:5173/`; el PIN de desarrollo se carga con `make dev-pin` si no está) y Playwright manejado desde tu carpeta temporal, o con el agente `pos:cajero-simulado`. Cada flujo se hace **tres veces**: solo teclado, solo mouse y mezclado con el lector (ráfaga rápida terminada en `Enter`). Sacá captura de cada error.

**Caja (lo más importante):**

1. Abrir turno con fondo fijo. Escanear, buscar por nombre, producto rápido, pesable por etiqueta de balanza y pesable a mano. Cambiar cantidad, borrar ítem, descuento por ítem y por ticket, cancelar ticket.
2. Los tres modos de teclado: en Escaneo las letras son comandos; en Búsqueda y Modal no. Una lectura del lector en el modal de cobro o en el recuadro de pesable se ignora con sonido de error; en un modal con campo de código lo llena.
3. Tickets en espera (`Q` y `Enter`), recuperar, descartar, con seña.
4. Cobro en una pantalla: efectivo con vuelto, transferencia (automática y a mano), QR, tarjeta en Point, tarjeta Manual (con y sin `controlar_lotes`), fiado, y **mixto** de dos y tres medios. Cuotas. Cancelar a mitad. Cerrar el modal con un cobro abierto. Doble `Enter` rápido.
5. Validaciones al abrir el cobro: DNI desde el tope de RN-09, CUIT y condición IVA, rubro no habilitado.
6. Con el falso en cada estado: pago aprobado, rechazado, vencido, sin respuesta. Que la pantalla nunca muestre «cobrado» sin estarlo ni deje cobrar dos veces.
7. Factura: `C` para efectivo y fiado, «Comprobante en trámite», reimpresión con `Alt+P`, consultar ventas con `Alt+T`, Nota de Crédito, facturar de nuevo un pago.
8. Devoluciones: de venta (entera y parcial), de seña, de envase; con y sin permiso del cajero.
9. Movimientos: retiro (`R`), ingreso (`Alt+I`), pago a proveedor (`Y`), abrir cajón (`G`).
10. Cliente en el ticket, cliente vencido, cobro de cuenta (`Alt+W`) en efectivo, con QR, con transferencia en espera, con saldo a favor; anular un cobro; corregir la deuda inicial.
11. Cierre X y Cierre Z: aviso de tickets en espera, conteo, nota, cobros recibidos mostrados, lote de tarjeta pendiente.
12. Operador: Dueño y Cajero, PIN una vez y verificado hasta salir, lo que cada uno no puede hacer.
13. **Offline:** con el backend sin salida a internet, efectivo, fiado, medios Manual, búsqueda y cierre tienen que andar. Y con el backend caído: qué ve el cajero, qué pasa al volver (`IndicadorConexion`, reconexión del WebSocket, pedido repetido).

**Gestión:**

14. Productos: alta con código (fuentes falsas), ficha, foto, grupos de precio, aumento masivo con redondeo, categorías, sinónimos, stock y ajustes, mermas, vencimientos, importar de StarPOS, exportar PLU de balanza.
15. Ofertas: precio, cantidad, combo, de grupo, por kilo; alertas; carteles y su cola de impresión.
16. Etiquetas de góndola: cola (`Alt+E`), modelos, reimpresión.
17. Compras: boleta (lectura con IA falsa), listas de corredores, reposición, agenda, impuestos.
18. Clientes: ficha, cuenta corriente, vencidos.
19. Cobros recibidos, «A revisar», facturar a mano, transferencia a elegir, conciliación, lotes de tarjeta, facturación pendiente (destrabar, reenviar, descartar).
20. Hoy, Informes, rentabilidad, Panel de control, auditoría.
21. Configuración: cuentas de cobro y Mercado Pago (conectar, elegir caja y terminal, comisiones), CUIT y ARCA, usuarios y permisos, impresora y prueba, backup y frase, Drive, asistente e IA, atajos, diagnóstico.
22. Asistente (con las llaves prendidas), emparejar un dispositivo, visor del cliente.

### Fase 3 — Auditoría del código

Subagentes en paralelo, uno por tema, con `pos:revisor-caja`, `pos:revisor-dinero`, `pos:revisor-rendimiento`, `pos:revisor-pruebas` y los skills `pos:frontend-svelte`, `pos:teclado-lector`, `impeccable`, `web-design-guidelines`.

**A. Dinero en pantalla:** los importes viajan en centavos enteros; ningún cálculo con `float` que decida un monto (vuelto, mixto, descuento, pesable); formato `$1.250,50`; coma y punto decimal al tipear.

**B. Estado y carreras:** respuestas que llegan tarde y pisan un estado más nuevo; doble envío; `clave_solicitud` e idempotencia generadas una vez por operación y reusadas al reintentar; efectos de runas (`$effect`) que se disparan de más o en bucle; stores que no se limpian al cambiar de operador o de turno.

**C. WebSocket y errores:** reconexión, mensajes perdidos, qué muestra cada error de la API (409, 400, 5xx, sin red) y si el mensaje es claro, corto y en rioplatense.

**D. Teclado y lector:** `frontend/src/teclado/` contra RN-15 y `config/atajos.json`; foco que se pierde; teclas de etapas posteriores deshabilitadas en `H`; atajos que chocan con el navegador o con Tauri.

**E. Interfaz gráfica (ADR 0028):** toda acción tiene un control visible además del atajo; nada depende solo del color; foco visible; contraste; textos que se cortan a 1366×768.

**F. Fidelidad al lienzo:** pantalla por pantalla contra `../pos-rediseno/desde-cero/`. Listá lo que falta, lo que sobra y lo que está distinto.

**G. Seguridad:** ningún secreto ni PIN en `localStorage`, en la URL, en la consola ni en un store que sobreviva al cambio de operador; `{@html}` con datos que vienen de afuera; el SVG de los modelos de etiqueta (lista blanca, ADR 0077); la configuración de Tauri (`frontend/src-tauri/`).

**H. Rendimiento:** tiempo de escaneo a ticket (< 300 ms), ticket de 50 ítems, lista de 4.000 productos, tamaño del build, trabajo de más en `CajaPC`.

**I. Pruebas:** specs de Playwright que no comprueban nada o que dependen del reloj o del orden; flujos de la Fase 2 sin ninguna spec; pruebas de Vitest que no fallarían si se rompe la lógica.

### Fase 4 — Comprobación

Ningún hallazgo crítico, alto o medio entra al informe sin reproducir: los pasos exactos, lo que se esperaba, lo que pasó, y una captura o la salida de la consola. Repetilo una segunda vez desde cero antes de anotarlo. Si no se reproduce siempre, decí cuántas veces de cuántas.

### Fase 5 — Informe

Escribí `docs/auditoria/INFORME_FRONTEND.md` con el formato de la sección 6 y hacé un solo commit: `Docs: auditoría del frontend <fecha>`.

## 4. Mercado Pago visto desde la pantalla

El frontend nunca llama a Mercado Pago: habla con el backend, que consulta por su cuenta (no hay webhooks; los estados llegan por WebSocket o por consulta a la API propia). Revisá:

- `frontend/src/stores/cobroCaja.svelte.ts`, `cobroQR.svelte.ts`, `cobroIntegradoCC.svelte.ts`, `flujoCobroCC.svelte.ts`, `esperaCC.svelte.ts`, `cobrosRecibidos.svelte.ts`, `pagosAvisos.svelte.ts`, `lotesTarjeta.svelte.ts`.
- `frontend/src/lib/cobro.ts`, `cobroQR.ts`, `cobroCajaPuro.ts`, `cobroIntegradoCC.ts`, `cobrosRecibidos.ts`, `cobrosFacturacion.ts`, `cierreCobros.ts`.
- `frontend/src/components/ModalCobro.svelte`, `ModalCobroCC.svelte`, `EsperaQR.svelte`, `EsperaPoint.svelte`, `EsperaTransferencia.svelte`, y las carpetas `cobro/`, `cobrocc/`, `cobros/`.
- La pantalla de cuentas en Configuración, contra las rutas `/api/cuentas-cobro/{id}/mp`, `/mp/verificar`, `/mp/quitar`, `/mp/cajas`, `/mp/sucursales`, `/mp/terminales`, `/mp/caja`, `/mp/terminal`, y `/api/cobros-recibidos*`, `/api/transferencias-a-elegir*`.
- Specs que ya existen: `cobro-qr`, `cobro-qr-serie`, `cobro-point`, `cobro-mixto-digital`, `cobro-cuenta-qr`, `transferencia-automatica`, `transferencia-ticket-espera`, `elegir-transferencia`, `cobros-recibidos`, `cobros-recibidos-facturacion`, `cuentas-mp`, `caracterizacion-dedupe-qr`, `caracterizacion-cobro-errores`.

Qué comprobar: que un cobro abierto bloquee agregar ítems; que cancelar espere la respuesta del backend antes de dejar cobrar de nuevo; que un pago que llega justo al cancelar no se pierda ni se duplique; que el token nunca vuelva a la pantalla después de cargarlo; que el nombre del pagador no aparezca donde no debe; que un 429 o una demora larga se le explique al cajero.

## 5. ARCA visto desde la pantalla

El frontend nunca llama a ARCA: todo pasa por el backend (`/api/fiscal/*`). Con `make dev` ARCA es falso (`POS_ARCA=falso`); no lo cambies. Revisá:

- `frontend/src/lib/fiscalApi.ts`, `fiscalCobro.ts`, `fiscalVista.ts`, `comprobantesApi.ts`, `notaCredito.ts`, `facturaDeNuevo.ts`, `receptorCobroCC.ts`, `topeApi.ts`, `topeVista.ts`, `visorFactura.ts`, `cobrosFacturacion.ts`.
- `frontend/src/stores/facturacionPendiente.svelte.ts`.
- `frontend/src/views/FacturacionPendiente.svelte`, `Conciliacion.svelte`; `frontend/src/components/ComprobantesVenta.svelte`, `IndicadorFacturacion.svelte`, `AvisoTope.svelte`, `ModalConsultarVentas.svelte`, y la parte de CUIT y ARCA de `components/configuracion/`.
- Specs que ya existen: `facturacion`, `facturacion-pendiente`, `fiscal-cuits`, `fiscal-tope`, `nota-credito`, `factura-de-nuevo-pago`, `consultar-ventas-factura`, `validacion-cobro`, `cobros-caja-facturar`, `cobros-recibidos-facturacion`, `cobro-cc-receptor`.

Qué comprobar:

1. Al abrir el cobro: desde el tope de RN-09 (**igual o superior**) pide DNI, CUIT o CUIL y no deja seguir sin él; CUIT con dígito verificador malo; condición IVA; rubro no habilitado con su confirmación. Probá un peso por debajo, justo en el tope y un peso por encima.
2. Una factura por cada pago digital en un cobro mixto: que la pantalla las muestre todas, cada una con su CUIT emisor.
3. `C` para efectivo y fiado: una sola vigente por venta; qué pasa al tocarla dos veces rápido.
4. Estados que ve el cajero: en trámite, autorizada, rechazada, incierta, vencida. Que el indicador de facturación no diga «todo bien» con algo trabado, y que cada estado diga qué hacer.
5. Facturación pendiente: destrabar, reenviar y descartar piden PIN del Dueño (un Cajero puede con ese PIN: `backend/internal/shared/permisos/rutas.go`; descartar es solo del Dueño si así lo dice la tabla: comprobalo); una NC rechazada no ofrece «descartar».
6. Nota de Crédito: no deja pasar el monto de la factura; con y sin devolución; motivo obligatorio; facturar de nuevo con el receptor corregido.
7. Cobros recibidos: «Facturar» a mano pide PIN del Dueño; el 409 `pago_anotado` muestra motivos y candidatos de forma que se entienda.
8. Tope del Monotributo: `AvisoTope`, carga de lo facturado afuera por mes, con PIN.
9. Configuración de un CUIT: cargar certificado y clave, probar la conexión, punto de venta, rubros. El certificado y la clave nunca vuelven a la pantalla. Que se vea claro si el sistema está en homologación o en producción.
10. Reimpresión y entrega (`Alt+P`, `Alt+T`): impreso, digital, rechazado.
11. Sin internet: la venta se confirma igual, la factura queda pendiente y el cajero lo ve.

## 6. Formato del informe

```
# Auditoría del frontend — <fecha>

- Base: rama y commit.
- Alcance y método.
- Punto de partida: resultado de make test-frontend, make build-frontend y make test-e2e (qué falló, textual).

## 1. Veredicto
Tres o cuatro líneas. Tabla de cantidad por gravedad. Tabla de estado por pantalla.

## 2. Hallazgos
Ordenados por gravedad. Cada uno:

### <ID> — <título en una línea>
- Gravedad: Crítico / Alto / Medio / Bajo
- Pantalla y archivos: ruta:línea
- Regla que rompe: RF/RN, ADR, regla de CLAUDE.md o artboard del lienzo
- Pasos para reproducir: numerados, con teclado, mouse o lector
- Se esperaba / Pasó
- Evidencia: captura en docs/auditoria/frontend/ o salida de consola
- Arreglo sugerido: qué cambiar, sin escribir el código
- Esfuerzo: S / M / L

## 3. Flujos recorridos
Los 22 de la Fase 2: bien / hallazgo <ID> / no se pudo probar (y por qué), por teclado, mouse y lector.

## 4. Mercado Pago en pantalla
Punto por punto.

## 5. ARCA en pantalla
Los 11 puntos, uno por uno.

## 6. Fidelidad al lienzo
Tabla por pantalla: falta / sobra / distinto.

## 7. Pruebas
Qué falla hoy, qué specs no comprueban nada, qué flujos no tienen spec.

## 8. Para el backend
Errores que viste y no son del frontend.

## 9. Observaciones
Opiniones y mejoras que no rompen ninguna regla.

## 10. Lo que no se revisó
Y por qué.
```

Gravedad: **Crítico** = la pantalla permite cobrar dos veces, muestra cobrado lo que no se cobró, pierde un ticket o expone un secreto. **Alto** = un flujo normal de caja o cierre no se puede terminar, o termina con un dato incorrecto, o una acción no tiene control visible. **Medio** = falla en un camino poco frecuente, mensaje que confunde, diferencia visible con el lienzo. **Bajo** = prolijidad.

Escribí el informe en español rioplatense, claro, para que lo lea el Dueño: frases cortas, sin jerga que no haga falta.
