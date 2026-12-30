# T-AND1-04: mapa del código (solo lectura; no corrí pruebas del repo)
Rutas relativas a /home/arod/Projects/pos. `B/`=backend/internal, `F/`=frontend/src.

## Lo más urgente
1. **La caja trata a un ENCARGADO como Dueño**: `B/shared/permisos/permisos.go:50` (`op.Rol != RolCajero` → pasa sin Vedadas ni filtro de costos). Hoy puede entrar: `CambiarOperador` (usuarios/operador.go:104) acepta cualquier rol y `OperadorDe` (:34) lo devuelve en CAJA.
2. **El celular lo trata como Cajero**: `permisos/celular.go:179-184`. Abre TODO lo `ConOperador` (vender, cobrar, clientes, deudas) y aplica Vedadas y filtro de costos.
3. Además, `OperadorDe` (:34) en PWA solo acepta RolCajero: hoy un encargado entra y el pedido siguiente da `sin_operador`.
4. **Ofertas**: `estado` vacío = ACTIVA; el PUT también edita ofertas ACTIVAS; `margen_minimo_pb` lo manda el cliente (vale 0), o sea que saltea RN-25.

## 1) Backend: dónde se distingue rol
Constantes: `B/shared/operador/operador.go:16-19`; alias en usuarios/servicio.go:43-44.

**PELIGROSOS A: "no es Cajero" = Dueño (o se saltea un control)**
- shared/permisos/permisos.go:50 (el principal)
- contabilidad/servicio/clientes.go:356 (cobro CC no efectivo sin PIN), :806 (límite de fiado sin PIN)
- contabilidad/servicio/cobro_integrado.go:696 (pago tardío sin PIN)
- contabilidad/servicio/cierres.go:450 `soloSuyos` (ve todos los cierres; usos :473, :482, :500)
- contabilidad/adaptadores/http/salud.go:42 (avisos del Dueño)
- fiscal/servicio/contingencia.go:545 (corregir y reenviar factura)
- backups/adaptadores/http/rutas.go:118 `operaCajero` (:88, :125)
- pos/servicio/pin.go:27 `esCajero` (uso cobro.go:277: digital a mano)
- catalogo/adaptadores/http/proveedores.go:138 (ve impuestos y pedido mínimo)
- shared/configuracion/http.go:186 (solo cambia el mensaje)
- usuarios/servicio.go:385 `RequierePIN`: los PIN fallidos de un no-Cajero cuentan contra el DUEÑO y lo pueden bloquear

**PELIGROSOS B: "no es Dueño" = Cajero**
- shared/permisos/celular.go:174, 179-184
- usuarios/cajeros.go:80 `cajeroActivo` y :228: aceptan cualquier no-Dueño. Sirve para baja/PIN/desbloqueo/reactivar, pero también para `PermisosDe`/`FijarPermisos` (permisos.go:50, 59)
- usuarios/operador.go:152 `guardarOperador` y celular.go:71: guardan a cualquier no-Dueño en `dispositivo.operador_usuario_id`

**Niegan a todo no-Dueño (seguros; revisar si RN-30 pide abrir)**
- catalogo/servicio/celular.go:140 (grupo de precio = solo Dueño :166; precio < costo rechazado :174 y auditado: ya cumple CP-125), :358 (el piso de costo del «+5 %» solo lo ve el Dueño)
- catalogo/servicio: stock.go:56, 312; stock_pendientes.go:26; grupos_precio.go:497; rubros.go:283-292 (usos :101, 127, 296, 322; categorizacion.go:50; productos.go:541); codigos.go:69; productos.go:664
- catalogo/adaptadores/http: productos.go:300 (`?revisar=`), celular.go:52 `duenoEnCelular` → productos.go:379 (proveedor en la ficha)
- contabilidad/adaptadores/http/mermas.go:47; shared/auditoria/http.go:51; compras_ia/adaptadores/http/categorizacion.go:220
- usuarios/permisos.go:83, 90 `CajeroPuede` (exige CAJERO en contexto y SQL); operador.go:73 `Exento`; http.go:221, 234
- tiemporeal/avisos.go:32: `avisosCelular` vacío, ningún celular recibe avisos

**Alta:** `CrearCajero` (cajeros.go:20) fija rol CAJERO en :54; `POST /api/usuarios` (http.go:282) no recibe rol. `primeruso_datos.go:107` cuenta solo CAJERO.

**Buscan usuarios por PIN**
- No hay búsqueda "por PIN" suelto: siempre va id + PIN. `credencial` (pin_celular.go:67) no filtra rol.
- Autorizar: `RequierePIN` (servicio.go:362) verifica solo contra el Dueño (`leerDueno`): el PIN del encargado no autoriza nada.
- Cambio de operador: PC operador.go:104 y `identificar` :125; celular celular.go:48 y pin_celular.go:80.
- PIN repetido: `exigirPINLibre` (pin_unico.go:29) mira todos los activos sin mirar rol: lo cubre solo.
- `GET /api/usuarios` (http.go:228) alimenta la lista de la PC y Configuración: trae a todos. `GET /api/celular/personas` (celular_http.go:180) también (ahí sí debe estar).

**SQL:** único CHECK de rol de usuario: `backend/migrations/0001_inicial.sql:13`. Ningún trigger, índice ni vista está sobre `usuario` ni mira su rol. 0045_asistente.sql:21 y oferta_item son otros «rol». Columnas sumadas: 0073 (puede_*), 0099 (ultimo_ingreso).

## 2) Celular
- **Lista:** `B/shared/permisos/celular.go:31`, `Celular map[string]Acceso`; niveles Publica, Vinculado, ConOperador, SoloDueno (:21-26). Falta un nivel/lista del Encargado: ninguno distingue Cajero de Encargado.
- **Middleware:** `AplicarCelular` (:135). Cadena en `backend/cmd/server/celulares.go:88-111`: ProtegerOrigenDe → IdentificarCelular → AplicarCelular → mux. Sin operador 403 `sin_operador`; no listada 403 `no_desde_celular`; no Dueño 403 `sin_permiso`.
- **Sesión:** usuarios/celular.go. Dueño en memoria con llave `X-Pos-Llave` y 15 min; el resto queda guardado en `dispositivo` sin vencer.
- **Filtro del Cajero:** `atenderCajero` (permisos.go:63): Vedadas (rutas.go:5) + rechaza costos en el cuerpo + saca `ClavesCosto` (filtro.go:13). `Vedadas` incluye todo ofertas, pedidos, compras y listas. El encargado necesita camino propio. `ClavesCosto` no tiene `margen_centavos`, `ganancia_*`, `ultimo_costo_centavos` ni `precio_costo_centavos`.

**Pruebas que controlan la lista**
- cmd/server/celulares_rutas_test.go:37 (todo patrón en `Celular` o en `cmd/server/testdata/rutas-sin-celular.txt`), :63 (copia exacta con nivel), :176 (401), :204 (403)
- B/shared/permisos/celular_test.go:103, 121, 155, 173, 195; cmd/server/celulares_permisos_test.go:36
- cmd/server/permisos_test.go:76-89 (toda ruta en Vedadas o Permitidas)

**Rutas abiertas hoy**
- Publica: `GET /{$}`, `/assets/`, `/sw.js`, `/celular/{archivo}`; `POST /api/celular/vincular`
- Vinculado: `GET /api/celular/sesion`, `/personas`; `POST /api/celular/operador`, `/operador/salir`; `GET /ws`
- ConOperador, catálogo: `GET /api/productos`, `/{id}`, `/{id}/codigos`, `/{id}/historial-precios`; `GET /api/rubros`, `/categorias`, `/caja/consultor/{codigo}`, `/catalogo/ean/{codigo}`, `/faltantes`; `POST|DELETE /api/productos/{id}/faltante`; `POST /api/celular/productos`, `/{id}/precio`, `/{id}/precio-subido`
- ConOperador, etiquetas: `GET|POST /api/etiquetas`; `GET .../datos`, `/modelos`, `/modelos/{id}`; `POST .../imprimir`, `/imprimir-modelo`, `/{id}/descartar`
- ConOperador, vender (vedar): `GET /api/caja/busqueda`; `/api/caja/ticket` y sus sub-rutas escanear, productos, pesables, items sumar/quitar/supr, cliente, cobrar, cancelar, cobro-qr (+verificar, cancelar), cobro-transferencia (+confirmar); `GET /api/celular/caja`, `/cuentas-cobro`, `/ventas/{id}`; `POST /api/celular/ventas/{id}/imprimir`
- ConOperador, clientes (vedar): `GET /api/clientes`, `/deudores`, `/{id}`, `/{id}/movimientos`, `/{id}/cobro-previa`; `/{id}/pagos` (+imprimir), `/{id}/cobro-integrado*`, `/{id}/transferencia*`; `GET /api/cobros-recibidos`, `POST .../actualizar`; `GET /api/celular/pagos-cuenta/{clave}`
- ConOperador, notas (RN-30 no las nombra: decidir): `GET|POST /api/notas-turno`, `POST .../{id}/hecha`
- SoloDueno: `GET /api/productos/{id}/ventas-resumen`, `POST /api/catalogo/precio-sugerido`, `GET /api/salud/avisos`; carteles: `GET /api/ofertas/carteles`, `/ofertas/{id}/cartel`, `/carteles`, `/carteles/modelos`, `/modelos/{id}`, `/modelos-fijos`; `POST /api/carteles/imprimir`, `/{id}/imprimir`, `/{id}/descartar`

## 3) Frontend
**PC**
- Tipos de dos roles: F/lib/operador.ts:8, gestion.ts:218, ventanaPin.ts:42, avisosCaja.ts:75.
- "No Cajero = todo": gestion.ts:227, 231, 247; operador.ts:26, 33; App.svelte:96; etiquetasPantalla.ts:15; ModalCobroCC.svelte:101; PestanasCobros.svelte:28; Configuracion.svelte:129. No importan si el encargado no puede operar la PC.
- Cambio de operador: F/components/caja/ModalOperador.svelte:70 (lista sin filtrar), :177 (no-Cajero dice «Dueño»).
- Usuarios: F/components/configuracion/Usuarios.svelte (301 líneas) :52 (`cajeros` = no Dueño), :199-208 (rótulo «Cajero»), :116/:133 permisos; UsuarioAlta.svelte (119) :42 y :95: el select «Qué puede» ya existe con una sola opción y el rol no viaja a la API. También UsuarioBaja, UsuarioCambioPin; PrimerUso.svelte:104.

**Celular (F/celular)**
- Ruteo por hash en AppCelular.svelte (216 líneas; if/else desde :137); secciones.ts: Inicio, Productos, Compras, Imprimir, Más.
- `Rol` en lib/apiCelular.ts:9. Rol: AppCelular:64, 152, 159, 173; Mas.svelte:35, 44; QuienSos.svelte:63; Ficha.svelte:41, 93, 99; Escaner.svelte:463; lib/fichaCelular.ts:152, 172, 180, 190 (costo solo DUENO); lib/cuentasMas.ts:21; lib/estado.ts:70, 126; stores/celular.svelte.ts:100-123; `conPin` en Cobrar:190, Vender:229, CobrarDeuda:174. Rótulos binarios: un encargado diría «Cajero».
- AppCelular:46-60: un cobro pendiente redirige a `#/mas/vender`.
- Vistas (líneas): Escaner 477, Carteles 279, Vender 250, Cobrar 195, CobrarDeuda 195, Etiquetas 159, Alta 155, Ficha 143, EsperaCobro 116, BuscarVender 103, Vincular 101, Productos 90, Inicio 86, Clientes 82, QuienSos 81, VentaHecha 80, CuentaCliente 79, CobrosRecibidos 76, CorteCobro 72, Mas 60, PinDeNuevo 56, Avisos 55, PantallaInicio 51, Faltantes 48, DeudaHecha 40, PantallaFaltantes 37, PantallaCobros 36, Instalar 36, CampoDelPin 31, SinConexion 24, NoVinculado 14. Componente CambiarPrecio 180. «Compras» hoy es solo faltantes.
- Tests: `*.test.ts` en lib/, stores/ y vistas/. e2e: frontend/e2e/celular.spec.ts (875), celular-productos.spec.ts (172), celular-vender.spec.ts (110). PC: usuarios, operador, operador-cajero.
- Diseño: docs/diseno/android/ (04 y 04b-04e-pantallas.html, sistema.css).

## 4) Rutas y servicios existentes (salvo lo marcado, todas Vedadas al Cajero y cerradas al celular)
**Ofertas** — B/ofertas/adaptadores/http/rutas.go:36-66, servicio/ofertas.go
- `POST /api/ofertas` → `Crear` :262. `PUT /{id}` → `Modificar` :327. `POST /{id}/activar` → `Activar` :441. `POST /{id}/finalizar` :496. `POST /simular` :554.
- Piso RN-25: `autorizarPiso` :207 (409 bajo piso; `forzar_bajo_piso` + PIN del Dueño); dominio/piso.go. También corre al guardar borradores.
- Usuario/rol: no mira rol. La tabla `oferta` NO guarda quién la creó. Auditoría: solo `OFERTA_BAJO_PISO`; alta, edición y activación comunes no dejan nada (la propuesta 0172 pide auditar el borrador).
- Modelo a copiar: `CrearBorradorAsistente` (servicio/borrador_asistente.go:19) fuerza BORRADOR, sin forzar, sin PIN, `MargenMinimoPB=nil`.
- Plata: `GET /api/ofertas` trae `ganancia_mes_centavos` y `vendido_milesimas`; toda oferta trae `evaluacion.margen_centavos`, `margen_pb`, costo (salida.go:31-47); `GET /{id}` y simular suman ritmo de ventas en unidades. `/{id}/resultado` trae ganancia. Conviene salida propia recortada.

**Pedidos** — B/catalogo/adaptadores/http/reposicion.go, servicio/reposicion.go
- `POST /api/pedidos` → `CrearPedido` :325. `PUT /{id}` → `ModificarPedido` :355 (solo BORRADOR, de cualquier autor). `POST /{id}/descartar` :389 (borrado físico). `POST /{id}/enviar` → :422. `GET /api/pedidos`, `/{id}`.
- Usuario: guarda `usuario_id` del operador (`actor`, servicio.go:557); no mira rol. Sin auditoría. Respuesta: costos (`ultimo_costo_centavos`, `total_costo_estimado_centavos`), sin ventas ni ganancias; trae `url_whatsapp` y `texto_vista_previa` aun en borrador: con eso se lo puede mandar igual.
- `GET /api/reposicion` (rutas.go:196) trae sugeridos, `vendido_milesimas` y tickets (unidades, no plata).
- Faltantes (ya abiertos en el celular): servicio/faltantes.go:16, 21, 65; guardan usuario, sin auditoría.

**Comparar costos**
- `GET /api/compras/listas/comparar?producto_id=&q=` → http/listas.go:44 → `CompararListasPagina` (servicio/listas.go:230): última cotización por proveedor activo, mejor costo y diferencia. Solo lectura, sin rol; costos, sin ventas. Solo cubre productos con lista de proveedor cargada.
- `producto_proveedor` NO es tabla: es un índice (0002_catalogo.sql:139). Compras reales: `GET /api/proveedores/{id}/productos` (servicio/proveedor_productos.go:28). Historial de costos: `GET /api/productos/{id}/historial` → `Historial` (servicio/productos.go:102).
- `GET /api/proveedores`: Permitida al Cajero en la PC, cerrada en el celular; el pedido la necesita.

**Alta**
- Celular: `POST /api/celular/productos` → http/celular.go `altaCelular` → `AltaDesdeCelular` (servicio/celular.go:370). NO acepta costo: sumarlo a `AltaCelular` (:69), a la huella (:378) y a los dos caminos (:394, :402). Solo por unidad.
- PC: `POST /api/productos` → `CrearProducto` (productos.go:161), con `costo_centavos`. Ninguna audita ni deja historial; en el celular queda `solicitud_celular.usuario_id`.

**Cambio de precio**
- `POST /api/celular/productos/{id}/precio` → `CambiarPrecioDesdeCelular` (servicio/celular.go:126): `precio_visto_centavos` (409 `precio_cambio`), clave de solicitud. Historial + `PRECIO_CAMBIADO` a nombre del operador; bajo el costo, `PRECIO_BAJO_RECHAZADO`. Devuelve producto con costo y margen, sin ventas.
- No abrir `PUT /api/productos/{id}`: cambia el costo.

## 5) Migraciones
- Última: **0136_indice_impresion_venta.sql**; sigue 0137.
- `usuario` la referencian 45 líneas con `REFERENCES usuario` en 34 migraciones: no se pueden rehacer las hijas. El runner (B/shared/db/migrar.go) corre cada archivo en una transacción con `foreign_keys=ON`.
- Receta: `docs/sistema/recetas/migracion.md`, «Rehacer una tabla»: `PRAGMA defer_foreign_keys = ON;` → copiar a auxiliar → DROP → **CREATE con el mismo nombre** → INSERT nombrando columnas → DROP auxiliar → reponer índices/triggers (usuario no tiene).
- Lo probé con sqlite3 3.54.1 en `:memory:` (no con modernc): así funciona y las FK quedan sanas. Con `usuario_nueva` + `RENAME` el COMMIT falla con «FOREIGN KEY constraint failed».
- Ejemplos: 0119_anulacion_cobro_cc.sql:57-87 (copia y mismo nombre); 0113, 0102 y 0074 (RENAME, rehaciendo también la hija). Ninguna migración usa aún `defer_foreign_keys`.
- Prueba modelo, con filas en la versión previa: migrations/anulacion_cobro_cc_test.go:32. Actualizar la lista de columnas de `usuario` en migrations/esquema_test.go:241.
