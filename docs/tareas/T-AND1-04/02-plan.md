# Plan — T-AND1-04 Encargado y vista simple

Estado: **aprobado por delegación el 2026-12-30, con los ajustes del final**. Riesgo: alto (permisos y migración).

## Resumen (lo que ve el Dueño)
- En la PC, con su PIN, da de alta un **Encargado** y prende o apaga la **vista simple** de cualquier persona.
- En el celular, el Encargado consulta precios y costos, compara proveedores, crea productos con costo, cambia precios (nunca bajo el costo), imprime etiquetas y carteles de ofertas activas, anota faltantes, y arma ofertas y pedidos en borrador.
- No vende, no cobra, no ve ganancias ni ventas y no entra a la caja. El servidor lo rechaza aunque lo pida por fuera de la pantalla. Activar la oferta y mandar el pedido siguen siendo del Dueño, en la PC.

## Diseño

### Datos: migración `0137_encargado_vista_simple.sql`
1. `PRAGMA defer_foreign_keys = ON;`. Rehacer `usuario` con el mismo nombre: auxiliar → DROP → CREATE → INSERT nombrando columnas → DROP auxiliar. Conserva las 14 columnas en su orden (ver `esquema_test.go:241`) y agrega al final `vista_simple INTEGER NOT NULL DEFAULT 0 CHECK (vista_simple IN (0,1))`. `rol IN ('DUENO','CAJERO','ENCARGADO')` y `CHECK (rol <> 'ENCARGADO' OR (puede_descuentos=0 AND puede_abrir_cajon=0 AND puede_devoluciones=0))`. No tiene índices ni triggers que reponer. Nunca `RENAME`: falla.
2. `oferta`: `armada_por_usuario_id INTEGER REFERENCES usuario (id)`, `clave_solicitud TEXT CHECK (length(clave_solicitud) BETWEEN 1 AND 100)` y `huella_solicitud TEXT CHECK (length(huella_solicitud) = 64)`, todas con NULL. Índice único parcial `oferta_clave_solicitud ... WHERE clave_solicitud IS NOT NULL`.
3. `pedido_proveedor`: `clave_solicitud`, `huella_solicitud` e índice iguales. El autor ya es `usuario_id`.

**No se usa `solicitud_celular`**: exige `producto_id` y `tipo IN ('PRECIO','ALTA')`, es de solo agregado, y un pedido descartado se borra físicamente. La clave va en la propia fila. Las columnas que no están en 7.2 (`armada_por_usuario_id`, claves y huellas) requieren ADR.

### Permisos (`shared/permisos`)
- `operador.RolEncargado = "ENCARGADO"`, con alias en `usuarios`.
- `Celular`: nivel nuevo `DuenoOEncargado`.
- Mapa nuevo `Encargado map[string]bool` en `permisos/encargado.go`. Para ese rol manda **solo** el mapa, sea cual sea el nivel.
- `AplicarCelular`, tras resolver el operador:
  - `DUENO`: pasa.
  - `CAJERO`: `SoloDueno` o `DuenoOEncargado` → 403; si no, `atenderCajero`.
  - `ENCARGADO`: `!Encargado[patron]` → 403 `sin_permiso` «Un encargado no puede hacer esto.»; si no, `atenderEncargado`.
  - Otro rol: 403.
- `atenderEncargado` nunca llama a `atenderCajero`. No mira el cuerpo: los costos solo los acepta el alta, y las demás rutas decodifican estricto. Reusa `filtrador` con el predicado de claves como campo. Saca a todo nivel cualquier clave que contenga `margen`, `ganancia`, `rentabilidad`, `vendid`, `ventas_` o `facturad`. `costo_*` y `precio_venta_centavos` pasan.
- `Aplicar` (caja): `DUENO` pasa; `CAJERO` por `atenderCajero` (`/ws` pasa como hoy); **cualquier otro rol, 403 también en `/ws`**.

### Las rutas que ya abre el celular: qué tiene el Encargado
| Rutas | Encargado | Por qué no filtra |
| :--- | :--- | :--- |
| `GET /api/productos`, `/{id}`, `/{id}/codigos`, `/{id}/historial-precios` | Sí | Se saca `margen_estimado_pb`; el historial es solo de precios |
| `GET /api/rubros`, `/api/categorias`, `/api/caja/consultor/{codigo}`, `/api/catalogo/ean/{codigo}` | Sí | Sin ventas; filtro por las dudas |
| `GET /api/faltantes`; `POST` y `DELETE /api/productos/{id}/faltante` | Sí | Sin plata |
| `POST /api/celular/productos`, `/{id}/precio`, `/{id}/precio-subido` | Sí | Devuelven el producto: filtro |
| Las 8 de `/api/etiquetas` abiertas hoy | Sí | Solo precio |
| `GET /api/ofertas/carteles`, `GET /api/carteles`, `POST /api/carteles/imprimir`, `/{id}/imprimir`, `/{id}/descartar` | Sí; pasan de `SoloDueno` a `DuenoOEncargado` | Las partes no traen margen ni costo; límites abajo |
| `GET /api/ofertas/{id}/cartel`, `/api/carteles/modelos`, `/modelos/{id}`, `/modelos-fijos` | No, siguen `SoloDueno` | Darían cualquier estado, o los modelos |
| `GET /api/productos/{id}/ventas-resumen`, `POST /api/catalogo/precio-sugerido`, `GET /api/salud/avisos` | No | Ventas, margen, avisos |
| `GET /api/caja/busqueda`, todo `/api/caja/ticket*`, `/api/celular/caja`, `/cuentas-cobro`, `/ventas/{id}` y su `/imprimir` | No | No vende |
| Todo `/api/clientes*`, `/api/cobros-recibidos*`, `/api/celular/pagos-cuenta/{clave}` | No | Clientes y deudas |
| `/api/notas-turno*` | No | Decidido |
| `Publica` y `Vinculado` (sesión, personas, operador, salir, `/ws`) | Igual que todos | Los avisos de `/ws` a celulares están vacíos |

Siguen cerradas para todo celular (403 `no_desde_celular`): `PUT /api/productos/{id}`, `POST /api/ofertas/{id}/activar`, `POST /api/pedidos/{id}/enviar` y el resto de `rutas-sin-celular.txt`. Eso cubre «cambiar costo, activar y mandar» de CP-124.

### «PELIGROSOS A» del mapa
| Lugar | Qué se hace |
| :--- | :--- |
| `permisos.go:50` | Se cambia (falla cerrada) |
| `usuarios/servicio.go:385` `RequierePIN` | Se cambia a `op.Rol != rolDueno`: los fallos cuentan contra quien opera, nunca contra el Dueño |
| `contabilidad` (clientes, cobro integrado, cierres, salud), `fiscal/contingencia`, `backups/rutas`, `pos/pin.go`, `configuracion/http.go`, `catalogo/http/proveedores.go:138` | **Inalcanzables**: no entra a la caja y sus rutas no están en `Encargado`. No se tocan; las cuida la prueba de lista exacta |

### Usuarios (`shared/usuarios`, `shared/sesion`)
- `CrearCajero` pasa a `CrearUsuario(ctx, rol, nombre, pin, aut, ...)`. `vista_simple` = 1 si es ENCARGADO. El detalle de `USUARIO_CREADO` suma `rol`.
- `OperadorDe`: en caja acepta un guardado solo si es CAJERO (un encargado guardado cae en «Dueño sin verificar», como una baja). En PWA acepta CAJERO y ENCARGADO.
- `CambiarOperador` en caja (`identificar`): si `credencial` da ENCARGADO, devuelve `ErrPINIncorrecto` **antes** de verificar. Sin intento, sin auditoría y sin calcular Argon2, idéntico a un id inexistente. `EntrarCelular` no cambia.
- `PermisosDe` y `FijarPermisos`: exigen CAJERO (`ErrSoloCajero`). Baja, PIN, desbloqueo y reactivar siguen con `cajeroActivo` y conservan `vista_simple`.
- `FijarVistaSimple(ctx, id, valor, aut, ...)`: cualquier usuario activo, también el Dueño. Audita `USUARIO_VISTA_SIMPLE` con `{antes, despues}`; sin cambio, no audita.
- `PersonaDe(ctx, id) (nombre, vistaSimple)` reemplaza a `NombreDe` en `sesion.OperadoresCelular`. `NombreDe` queda para la caja.
- **`GET /api/usuarios`**: por defecto ya **no trae encargados**, así ningún cliente viejo los ofrece para operar. Con `?incluir_bajas=1` pedido por el Dueño (Configuración ya lo usa) vienen todos. `HistorialPrecio.svelte:155` pasa a `listarUsuarios(true)`: sin eso los cambios de un encargado saldrían con «—». Quedan igual `ModalOperador` y `PrimerUso`.

### Ofertas (`ofertas/servicio/borrador_celular.go`)
- `Guardada` y `Oferta` suman `ArmadaPorID` y `ArmadaPor` (nombre). `Insertar` guarda `operador.ID(ctx)` en **toda** alta, también de la PC; NULL en las viejas. Hay que anotar «ofertas lee usuario» en `cruces_tablas_test.go`.
- Alcance: ENCARGADO ve y toca solo donde `ArmadaPorID` es él; lo ajeno da 404. DUENO, todos los BORRADOR.
- `editable`: BORRADOR, tipo PRECIO o CANTIDAD, sin grupo y con un solo producto.
- Crear: `Estado=BORRADOR`, `ForzarBajoPiso=false`, `PIN=""`, `MargenMinimoPB=nil`. Con clave y huella (incluye usuario) dentro de la transacción de `crear`. Clave repetida con igual huella devuelve la existente sin escribir.
- Editar: partir `Modificar` en `modificar(ctx, id, p, control func(Guardada) error, tras ...)`. `control` (autor, BORRADOR, editable) corre al leer **y otra vez dentro de la transacción**, por si el Dueño la activó en el medio. Usa el mayor entre el margen guardado y el del sistema.
- Descartar: BORRADOR → FINALIZADA (la transición que ya hace `Finalizar`), con el mismo control en la transacción. Ya FINALIZADA: 204 sin auditar.
- Bajo el piso: se rechaza siempre. Este servicio reemplaza el texto de `bajo_piso` por uno sin porcentaje.
- Auditoría en la misma transacción, solo si opera un ENCARGADO: `OFERTA_BORRADOR`, detalle `{accion: alta|edicion|descarte, titulo, precio_centavos}`.
- Carteles con ENCARGADO, validado en `servicio/carteles.go` y `cola_cartel.go`:
  - `GET /api/ofertas/carteles`: solo `vigentes=1`; con `ids`, 403.
  - Imprimir: `oferta_id` obligatorio, sin `modelo_id`, oferta ACTIVA y `desde <= ahora < hasta` (criterio de `CartelesVigentes`).
  - Reintentar: el mismo control sobre la fila guardada.

### Pedidos, costos y alta (`catalogo/servicio/borrador_pedido_celular.go`, `celular.go`)
- Mismo alcance por `usuario_id`. Crear con `IncluyeCostos=false`. Editar conserva `incluye_costos`, y la sugerida guardada de cada producto. El control de autor y BORRADOR va dentro de la transacción. Auditoría `PEDIDO_BORRADOR`, detalle `{accion, proveedor_id, renglones}`, solo ENCARGADO.
- Alta: `Costo` y `CostoIVAPB` opcionales. La huella suma esos campos solo si hay costo. Camino con código: `DatosProductoRapido` ya los tiene. Sin código: `sumarIVATx` antes de `crearProductoTx`. Con el costo final resuelto, si `costo > precio`, error y rollback; vale también para el Dueño en el celular. `ErrExtrasSoloDueno` deja pasar el IVA al ENCARGADO; el grupo sigue solo del Dueño.
- `PrecioSubido`: el piso de costo también corre para ENCARGADO, que ya ve el costo.
- `CambiarPrecioDesdeCelular` no se toca: ya cumple CP-125 y el rechazo de grupo.

### Sin cambios
Puertos y adaptadores nuevos: ninguno. Outbox: ninguno. Estados de 7.4: ninguno.

## Contrato de la API
Comunes del celular: 401 `celular_no_vinculado`, 403 `sin_operador`, 403 `sin_permiso`. JSON desconocido o mal formado: 400 `datos_invalidos` «Los datos enviados no son válidos.» (mandar `estado`, `margen_minimo_pb`, `forzar_bajo_piso` o `pin` a un borrador cae acá).

**Caja**
| Ruta | Pide | Devuelve | Errores | PIN |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/usuarios[?incluir_bajas=1]` | — | `{usuarios:[{id,nombre,rol,bloqueado_hasta,activo,ultimo_ingreso,vista_simple}]}` | — | No |
| `POST /api/usuarios` | `{nombre, rol?: "CAJERO"\|"ENCARGADO", pin_cajero, pin}`; sin `rol`, CAJERO | 201 `{usuario}` | Los de hoy; otro rol: 400 `datos_invalidos`; formato con encargado: 400 `pin_formato` «El PIN del encargado tiene que tener de 4 a 8 números.» | Dueño |
| `PUT /api/usuarios/{id}/vista-simple` (nueva; `Vedadas` y `rutas-sin-celular.txt`) | `{vista_simple: bool, pin}`; `vista_simple` obligatorio | 204 | 404 `no_existe`; los de PIN de siempre | Dueño |
| `GET` y `PUT /api/usuarios/{id}/permisos` | igual | igual | Encargado: 409 `solo_cajero` «Estos permisos son solo de los cajeros.» | igual |
| `GET /api/ofertas`, `/{id}` | — | suma `armada_por: string\|null` | — | Dueño |

**Celular** (nuevas: `DuenoOEncargado`, en `Encargado` y en `Vedadas`; las registra `RutasCelular` de cada módulo)
| Ruta | Pide | Devuelve | Errores propios |
| :--- | :--- | :--- | :--- |
| `GET /api/celular/sesion`, `POST /api/celular/operador` | igual | `operador` suma `vista_simple: bool` | — |
| `GET /api/celular/ofertas` | — | `{ofertas:[OfertaCelular]}`, solo BORRADOR, la más nueva primero | — |
| `GET /api/celular/ofertas/{id}` | — | `{oferta}` | 404 `no_existe` «Esa oferta no existe.» |
| `POST /api/celular/ofertas/simular` | `OfertaPedido` sin clave, más `oferta_id?` | `{precio_normal_centavos, precio_oferta_centavos, costo_total_centavos, costo_estimado, bajo_minimo, se_pisa_con:[{oferta_id,titulo,vigencia_desde,vigencia_hasta}]}` | 400 `datos_invalidos` |
| `POST /api/celular/ofertas` | `OfertaPedido` + `clave_solicitud` | 201 `{oferta}`; repetida, 200 | 409 `bajo_piso` «Queda por debajo del mínimo. Probá con un precio más alto.»; 409 `clave_repetida` «Ese pedido ya se usó con otros datos. Probá de nuevo.» |
| `PUT /api/celular/ofertas/{id}` | `OfertaPedido` | 200 `{oferta}` | 404; 409 `bajo_piso`; 409 `ya_no_es_borrador` «El Dueño ya activó o terminó esa oferta.»; 409 `solo_en_pc` «Esta oferta se edita en la PC.» |
| `POST /api/celular/ofertas/{id}/descartar` | — | 204 | 404; 409 `ya_no_es_borrador` |
| `GET /api/celular/proveedores` | — | `{proveedores:[{id,nombre}]}`, activos, por nombre | — |
| `GET /api/celular/pedidos` | — | `{pedidos:[{id,proveedor_id,proveedor_nombre,armado_por,cantidad_items,total_costo_estimado_centavos,updated_at}]}`, solo BORRADOR | — |
| `GET /api/celular/pedidos/{id}` | — | `{pedido}` | 404 `no_existe` «Ese pedido no existe.» |
| `POST /api/celular/pedidos` | `{proveedor_id, items:[{producto_id,cantidad_milesimas,unidades_por_pack,piezas?}], clave_solicitud}` | 201 `{pedido}`; repetida, 200 | 400 y 409 de hoy («El proveedor está dado de baja.», «Ese producto se pide en unidades enteras.»); 409 `clave_repetida` |
| `PUT /api/celular/pedidos/{id}` | igual, sin clave; el proveedor no cambia | 200 `{pedido}` | 404; 409 `pedido_no_editable` |
| `POST /api/celular/pedidos/{id}/descartar` | — | 204 | 404 (la app lo toma como hecho); 409 `pedido_no_editable` |
| `GET /api/celular/productos/{id}/costos` | — | `{producto_id, costo_actual_centavos, costo_actual_real, cotizaciones:[{proveedor_id,proveedor_nombre,costo_unitario_centavos,vigencia_desde,es_mejor,estimado,precios_con_iva}]}`; sin listas, `[]` | 404 `no_existe` |
| `POST /api/celular/productos` | suma `costo_centavos?` y `costo_iva_pb?` (0, 1050 o 2100; 0 = ya es el final) | igual | 409 `precio_bajo_costo` «El precio queda por debajo del costo. No se creó.»; al Cajero, 403 `sin_permiso_costos` como hoy |
| `GET /api/ofertas/carteles`, `POST /api/carteles/imprimir`, `/{id}/imprimir` | igual | igual | Encargado fuera de lo permitido: 403 `sin_permiso` «Solo se imprimen carteles de ofertas activas.» |

- `OfertaPedido`: `{titulo, tipo:"PRECIO"|"CANTIDAD", producto_id, precio_centavos, cantidad_minima?, vigencia_desde, vigencia_hasta, dias_semana?}`. Título vacío = nombre del producto. Pesable: solo PRECIO, por kilo.
- `OfertaCelular`: `{id, titulo, tipo, producto_id, producto_nombre, pesable, precio_centavos, cantidad_minima, vigencia_desde, vigencia_hasta, dias_semana, armada_por, editable, precio_normal_centavos, costo_total_centavos, costo_estimado, bajo_minimo, se_pisa_con, updated_at}`. En CANTIDAD, precio normal y costo son por el total de unidades. Si no es editable por varios productos, `producto_id` null.
- `pedido`: `{id, proveedor_id, proveedor_nombre, armado_por, total_costo_estimado_centavos, updated_at, items:[{producto_id,descripcion,tipo,cantidad_milesimas,unidades_por_pack,piezas,ultimo_costo_centavos}]}`. Sin teléfono, texto ni enlace de WhatsApp.
- Con el DTO propio alcanza; el filtro de salida es la segunda barrera.
- Eventos de WebSocket: ninguno nuevo.

## Tandas de F3 y archivos
**1. Rol y permisos.** `backend/migrations/0137_*.sql`; `shared/operador/operador.go`; `shared/permisos/{celular,permisos,filtro,rutas,encargado}.go`; `shared/usuarios/{cajeros,operador,permisos,servicio,http}.go` y `vista_simple.go` (nuevo); `shared/sesion/celular_http.go`; `cmd/server/testdata/rutas-sin-celular.txt`. El mapa `Encargado` arranca con las rutas que ya existen; los carteles se abren recién en la 2, junto con su control.

**2. Backend de ofertas, pedidos, costos y alta.** `ofertas/servicio/{servicio,ofertas,carteles,cola_cartel}.go`, `borrador_celular.go` (nuevo); `ofertas/adaptadores/sqlite/repositorio.go`; `ofertas/adaptadores/http/{salida,celular}.go` (nuevo el segundo, `RutasCelular`); `catalogo/servicio/{celular,productos}.go`, `borrador_pedido_celular.go` (nuevo); el repositorio sqlite de pedidos; `catalogo/adaptadores/http/{celular,borradores_celular}.go` (nuevo el segundo); `catalogo/dominio/errores.go`; `cmd/server/main.go:799,888`; `permisos/{celular,encargado,rutas}.go`; `cruces_tablas_test.go`.

**3. Frontend PC.** `lib/operadorApi.ts` (rol en `crear`, `vistaSimple`, `fijarVistaSimple`), `Usuarios.svelte` (rótulo «Encargado»; llave «Vista simple en el celular» para cualquier activo; las tildes de permisos solo con un Cajero), `UsuarioAlta.svelte` (opción Encargado; el rol viaja), `HistorialPrecio.svelte`, `lib/ofertasApi.ts`, `FichaOferta.svelte` y `ListaOfertas.svelte` («La armó Marta» en un borrador que no es del Dueño), `lib/auditoriaVista.ts` (3 acciones). `ModalOperador.svelte` no cambia. Los tipos de rol de `operador.ts` y `gestion.ts` tampoco: el encargado no opera la caja.

**4. Frontend celular.**
- `lib/apiCelular.ts`: rol y `vistaSimple`.
- `lib/accesoCelular.ts` (nuevo): `rotuloRol`, `botonesDe(rol)`, `puedeVer(rol, partes)`. Una ruta no permitida vuelve a Inicio. Reemplaza los rótulos binarios de `QuienSos` y `Mas`.
- `AppCelular.svelte`: clase `simple` en `.app`. Al Encargado no lo redirige a un cobro pendiente ni le pide `cuentasMas`.
- `celular.css`: `.app.simple` solo pisa tokens (`--l-*`, `--toque`, `--alto-*`); nada de estilos duplicados.
- `vistas/InicioSimple.svelte`: Encargado y Dueño, cinco botones; Cajero, tres. Al pie, «Cambiar de persona», y «Más» solo para Cajero y Dueño.
- `componentes/Barra.svelte`: «Volver» e «Inicio» fijos en vista simple; ahí no va la barra de secciones. `componentes/Confirmar.svelte`: qué va a pasar, antes de guardar o imprimir en precio, alta, etiquetas, carteles, oferta y pedido.
- `vistas/{Ofertas,OfertaBorrador,Pedidos,PedidoBorrador,CompararCostos}.svelte` y `lib/{ofertasCelular,pedidosCelular,costosCelular}.ts`, con `crearSolicitud` para las claves.
- Ajustes: `Ficha` (costo sin ganancia, comparar costos, aviso de grupo), `Alta` (costo e IVA), `CambiarPrecio` (anterior y nuevo juntos), `Carteles` (sin pedir modelos), `PantallaInicio` (sin notas), `Mas`, `Escaner:463`, `fichaCelular.ts:152-190` (no pide `ventas-resumen`; muestra costo).
- Vista común del Encargado y el Dueño: Ofertas entra por «Más»; Pedidos, por «Compras».
- Sin señal, los borradores no se encolan: «Sin conexión con el local. No se guardó.» y queda lo escrito.
- Lámina: `docs/diseno/android/04f-pantallas.html` (en dibujo). Tiene que incluir también Usuarios y Usuario nuevo de la PC. **Las tandas 3 y 4 no empiezan sin esa lámina aprobada.**

## Plan de pruebas (base; lo completa `qa-pruebas`)
| Tanda | Prueba | Cubre |
| :--- | :--- | :--- |
| 1 | `TestMigracion0137_Encargado`: base en 0136 **con filas** hijas; `foreign_key_check` vacío, columnas y datos intactos, encargado con permiso rechazado | 7.2 |
| 1 | `TestCelular_ListaExactaDelEncargado`; todo `DuenoOEncargado` está en `Encargado`; ningún `SoloDueno` está; rol desconocido, 403 | RN-30 |
| 1 | `TestCelular_FiltroDelEncargado` (claves anidadas; costo queda) y `TestPermisos_CajaFallaCerrada` (con `/ws`) | CP-124, RN-30 |
| 1 | `cmd/server`: el Encargado recorre **todos** los patrones; los no listados dan 403 sin correr el manejador | CP-124 |
| 1 | `TestEncargado_NoOperaLaCaja`: no figura en la lista; PIN bueno y malo dan lo mismo, sin sumar intentos ni auditar; guardado a mano no opera; en PWA sí | CP-127, RF-26 |
| 1 | Alta, baja, bloqueo, reactivar, PIN repetido, permisos 409; vista simple con PIN, auditoría y sesión | RF-26, RN-21 |
| 1 | `TestVistaSimple_NoCambiaPermisos`: mismo recorrido de rutas prendida y apagada | CP-128 |
| 2 | Precio $1.900 con costo $1.500: $2.100 guarda y audita a su nombre; $1.400 no; igual al costo, sí; grupo, 403 | CP-125 |
| 2 | Oferta del celular: la caja cobra el precio normal; tras `Activar` cobra el de oferta | CP-126 |
| 2 | Bajo el piso: 409 sin porcentaje; `forzar_bajo_piso`, `pin` y `estado` en el cuerpo, 400; edición no baja el margen | RN-25 |
| 2 | Clave repetida (igual, distinta, otra persona, dos a la vez); ajeno, 404; activada entre leer y guardar, 409; auditoría por acción | RN-30, RN-21 |
| 2 | Las respuestas reales al Encargado no traen claves prohibidas ni teléfono | CP-124 |
| 2 | Carteles: borrador, programada, vencida, `ids`, `modelo_id` y reintento de una terminada, rechazados | RN-30, RF-16 |
| 2 | Alta con costo final, IVA 21 % y 10,5 %, bajo costo sin fila creada, y Cajero 403 | RF-92, RN-30 |
| 3 | Vitest de `operadorApi` y `UsuarioAlta`; e2e `usuarios.spec.ts` y `operador.spec.ts` | RF-26, CP-127 |
| 4 | Vitest de `accesoCelular`, `InicioSimple`, `ofertasCelular`, `pedidosCelular`, `Confirmar`; e2e nueva `celular-encargado.spec.ts` | RF-99, CP-124 a CP-128 |

**Pruebas existentes a actualizar:** `migrations/esquema_test.go:241`, `ofertas_test.go` y la de pedidos si listan columnas; `cmd/server/celulares_rutas_test.go:63` y `permisos/celular_test.go` (listas exactas, 5 carteles de nivel); `cmd/server/permisos_test.go`; las que llaman a `CrearCajero`; los dobles de `OperadoresCelular`; `operadorApi.test.ts` (cuerpo de `crear`); `cruces_tablas_test.go`; `vistas.test.ts` y `mas.test.ts`. Revisar dobles con `Rol: ""`, que hoy pasan como Dueño y ahora dan 403.

## Verificación
`make test`, `make lint`, y `SPEC=` con lo que diga `specs_afectadas.py` al cierre. Documentación generada con `python3 -B scripts/documentacion/generar.py`. [Persona]: probar la vista simple con quien la va a usar.

## Decisiones
- **ADR 0147** «Encargado: lista propia cerrada, borradores del celular con clave en la fila y vista simple». Cubre la rehechura de `usuario`, las columnas fuera de 7.2, la caja que falla cerrada, `GET /api/usuarios` sin encargados por defecto, el autor de cada oferta y el descarte como FINALIZADA.
- Propuestas al maestro: ninguna obligatoria. Conviene una de texto para sumar a 7.2 las columnas de autor y clave.
- Dependencias nuevas: ninguna.
- **Documentación:** `CHANGELOG.md`; `docs/decisiones/README.md`; `docs/sistema/modulos/{shared-seguridad,ofertas,ofertas-carteles,catalogo-productos,catalogo-precios,catalogo-proveedores}.md`; `flujos/{permisos-y-pin,ofertas,cambio-de-precio,etiquetas-y-carteles,vincular-celular}.md`; `datos/{usuarios-y-auditoria,ofertas-carteles-etiquetas,stock-y-compras}.md`; `frontend/{celular,gestion-configuracion,gestion-ofertas-y-etiquetas}.md`; `recetas/{migracion,ruta}.md` (primer `defer_foreign_keys`; tercer lugar donde decidir una ruta). `.claude/rules/seguridad.md`: qué se le saca al Encargado y `SiemprePIN` también para el código de vinculación.

## Revisores previstos
revisor-alcance, verificador, revisor-seguridad, revisor-datos, revisor-dinero (piso, IVA del costo), revisor-pruebas, revisor-caja, disenador (comparación lado a lado).

## Fuera de alcance
Lo de `01-analisis.md`; combos, venta cruzada y ofertas de grupo en el celular; activar o mandar desde el celular; modelos subidos y PDF; cola sin conexión.

## Riesgos
- **Rehacer `usuario`** (45 referencias): el mapa lo probó con `sqlite3`, no con el SQLite del proyecto. Primer paso de la tanda 1: la prueba de migración. Si falla, frenar y replantear.
- **Una ruta nueva mal clasificada:** ahora se decide en tres lugares (`Celular`, `Encargado`, `Vedadas`). Lo cuidan las listas exactas y el recorrido de todos los patrones.
- **El cartel es una imagen que arma el celular:** el servidor controla oferta, versión y tamaño, no el dibujo. Es lo mismo que hoy con el Dueño.
- **Dueño y encargado editan el mismo borrador:** vale el último guardado; activar o mandar en el medio sí se detecta.
- **Vista simple con la app abierta:** rige en el próximo `GET /api/celular/sesion`.
- **Tamaño:** si no entra en una sesión, cortar entre la 2 y la 3. El backend queda completo y cerrado sin pantallas.

Alternativas descartadas: guardar la clave en `solicitud_celular` (obliga a rehacer una tabla de registro); abrir `/api/ofertas` y `/api/pedidos` filtrados (traen margen, ventas y WhatsApp, y el PUT toca activas); `?operables=1` en `GET /api/usuarios` (un cliente viejo mostraría al encargado).

## Ajustes al aprobar (mandan sobre lo de arriba)
- **Láminas aprobadas:** `docs/diseno/android/04f-pantallas.html` y las tres de `docs/diseno/desde-cero/propuestas-2026-12-30-encargado/`. Donde el plan y la lámina difieren en pantalla o texto, gana la lámina.
- El precio mínimo de una oferta no viaja ni se muestra: dejaría sacar el margen mínimo. Solo `bajo_minimo`.
- `GET /api/celular/productos/{id}/costos` suma `ultima_compra: {proveedor_nombre, fecha, costo_unitario_centavos}|null` y `vieja: bool` (lista de más de 30 días) por cotización.
- Vista simple: pie fijo con «Volver» e «Inicio», sin barra de secciones. Carteles dentro de Ofertas. Vista común del Encargado: Compras con Faltantes, Pedidos y Ofertas; el Dueño, igual.
- «Se acabó» y las etiquetas también confirman en la vista simple.
- Lo activado, mandado o descartado sale de la lista sin aviso.
