package permisos

// Vedadas son los patrones exactos del mux que el Cajero no puede usar (plan T-PC4-02,
// «Rutas vedadas al Cajero»). Se comparan con el patrón que devuelve mux.Handler.
var Vedadas = map[string]bool{
	"GET /api/dispositivos":                                      true, // RF-23, T-AND1-01: vincular y dar de baja celulares, solo el Dueño
	"GET /api/sorteos":                                           true, // RF-100: el Cajero solo ve en-marcha, cupones, gratis y reimprimir
	"POST /api/sorteos":                                          true,
	"GET /api/sorteos/{id}":                                      true,
	"PUT /api/sorteos/{id}":                                      true,
	"POST /api/sorteos/simular":                                  true,
	"POST /api/sorteos/{id}/suspender":                           true,
	"POST /api/sorteos/{id}/reanudar":                            true,
	"POST /api/sorteos/{id}/ganador":                             true,
	"POST /api/sorteos/{id}/retiro":                              true,
	"POST /api/dispositivos/codigo":                              true,
	"POST /api/dispositivos/codigo/anular":                       true,
	"POST /api/dispositivos/{id}/baja":                           true,
	"PUT /api/usuarios/{id}/vista-simple":                        true, // T-AND1-04: solo el Dueño
	"POST /api/clientes/{id}/baja":                               true, // lienzo L-Sin-turno: la baja de un cliente es solo del Dueño
	"GET /api/lotes-tarjeta":                                     true, // RN-21, RN-22: «solo el Dueño»
	"POST /api/lotes-tarjeta/controlar":                          true,
	"GET /api/caja/cierres/{id}/resumen-diario":                  true, // RF-58, T-NUE-23: «Solo el Dueño»
	"GET /api/caja/turno/aviso-retiro":                           true, // RF-20, T-NUE-130: el Cajero cuenta sin pistas
	"GET /api/ia/modelos/disponibles":                            true, // T-NUE-156: sale a Gemini con la clave; solo el Dueño
	"POST /api/ia/categorizacion/sugerir":                        true, // RF-62: consume el cupo de la IA y lee el catálogo
	"POST /api/ia/categorizacion/sugerir-filas":                  true,
	"POST /api/catalogo/categorizacion/aplicar":                  true, // RF-62: cambia categoría y marca; lo confirma el Dueño
	"POST /api/categorias/{id}/baja":                             true, // como crearlas y modificarlas, solo el Dueño
	"POST /api/categorias/{id}/reactivar":                        true,
	"POST /api/rubros/{id}/baja":                                 true, // crear y renombrar sí puede el Cajero
	"POST /api/rubros/{id}/reactivar":                            true,
	"POST /api/productos/{id}/reactivar":                         true, // darlo de baja sí puede el Cajero
	"POST /api/etiquetas/modelos/validar":                        true, // RF-15, T-PC6-21: modelos de etiqueta, solo el Dueño (D4)
	"POST /api/etiquetas/modelos":                                true,
	"POST /api/etiquetas/modelos/{id}/predeterminado":            true,
	"POST /api/etiquetas/modelos/{id}/baja":                      true,
	"POST /api/etiquetas/modelos/{id}/restaurar":                 true,
	"POST /api/etiquetas/modelos/{id}/prueba":                    true,
	"POST /api/etiquetas/modelos/prueba":                         true,
	"GET /api/productos/{id}/etiqueta":                           true,
	"POST /api/productos/{id}/foto/quitar-fondo":                 true, // RF-56, T-PC6-13: solo el Dueño (cuesta plata)
	"POST /api/productos/{id}/foto/volver":                       true, // RF-56: deshace «Quitar fondo», que es del Dueño
	"GET /api/catalogo/ean/{codigo}/foto-sugerida":               true, // RF-12, T-DIS-22: la foto sugerida la baja el servidor; solo el Dueño
	"POST /api/productos/{id}/foto/sugerida":                     true,
	"POST /api/productos/{id}/foto/sugerida/buscar":              true,
	"GET /api/fotos-internet":                                    true,
	"POST /api/fotos-internet/buscar":                            true,
	"POST /api/fotos-internet/detener":                           true,
	"GET /api/fotos-internet/por-revisar":                        true,
	"POST /api/productos/{id}/foto/sugerida/descartar":           true,
	"POST /api/productos/{id}/stock/ajuste":                      true, // RF-19, T-PC6-04: solo el Dueño verificado
	"GET /api/productos/{id}/stock/movimientos":                  true, // RF-19, propuesta 0133: solo el Dueño, como el historial de costos
	"GET /api/reposicion":                                        true,
	"GET /api/pedidos":                                           true,
	"POST /api/pedidos":                                          true,
	"GET /api/pedidos/{id}":                                      true,
	"PUT /api/pedidos/{id}":                                      true,
	"POST /api/pedidos/{id}/descartar":                           true,
	"POST /api/pedidos/{id}/enviar":                              true,
	"GET /api/pedidos/encargo/opciones":                          true, // T-AND2-03, RF-78
	"POST /api/pedidos/{id}/encargar":                            true,
	"GET /api/pedidos/{id}/encargo":                              true,
	"GET /api/pedidos/{id}/encargo/fotos/{foto}":                 true,
	"GET /api/pedidos/{id}/recepcion":                            true, // T-AND3-06, RF-98
	"GET /api/pedidos/{id}/recepcion/fotos/{foto}":               true,
	"GET /api/pedidos/{id}/comparacion":                          true,
	"POST /api/pedidos/{id}/recibido":                            true,
	"POST /api/pedidos/{id}/anular":                              true,
	"GET /api/pagos-pendientes":                                  true,
	"POST /api/pagos-pendientes":                                 true,
	"GET /api/pagos-pendientes/avisos":                           true,
	"GET /api/pagos-pendientes/{id}":                             true,
	"POST /api/pagos-pendientes/{id}/pagado":                     true,
	"POST /api/pagos-pendientes/{id}/anular":                     true,
	"POST /api/pagos-pendientes/{id}/reabrir":                    true,
	"GET /api/sinonimos":                                         true,
	"POST /api/sinonimos":                                        true,
	"DELETE /api/sinonimos/{id}":                                 true,
	"POST /api/sinonimos/{id}/activar":                           true,
	"POST /api/sinonimos/{id}/desactivar":                        true,
	"GET /api/cuits":                                             true,
	"POST /api/cuits":                                            true,
	"PUT /api/cuits/{cuit}":                                      true,
	"POST /api/cuits/{cuit}/baja":                                true,
	"POST /api/cuits/{cuit}/reactivar":                           true,
	"GET /api/fiscal/cuits":                                      true,
	"PUT /api/fiscal/cuits/{cuit}":                               true,
	"GET /api/fiscal/cuits/{cuit}/rubros":                        true,
	"PUT /api/fiscal/cuits/{cuit}/rubros":                        true,
	"POST /api/fiscal/cuits/{cuit}/certificado":                  true,
	"POST /api/fiscal/cuits/{cuit}/wsaa/probar":                  true,
	"GET /api/fiscal/topes":                                      true,
	"GET /api/fiscal/conciliacion":                               true,
	"GET /api/fiscal/exportacion/comprobantes":                   true,
	"GET /api/fiscal/exportacion/paquete":                        true,
	"POST /api/fiscal/topes":                                     true,
	"PUT /api/fiscal/topes/{id}":                                 true,
	"GET /api/informes/control":                                  true,
	"GET /api/auditoria":                                         true,
	"GET /api/auditoria/filtros":                                 true,
	"GET /api/informes/control.csv":                              true,
	"POST /api/informes/control/imprimir":                        true,
	"GET /api/informes/rentabilidad.csv":                         true,
	"POST /api/informes/rentabilidad/imprimir":                   true,
	"GET /api/mermas.csv":                                        true,
	"POST /api/mermas/imprimir":                                  true,
	"GET /api/auditoria.csv":                                     true,
	"GET /api/compras":                                           true,
	"GET /api/compras/{id}":                                      true,
	"POST /api/compras/{id}/aplicar-precios":                     true,
	"POST /api/compras/{id}/anular":                              true,
	"POST /api/compras/{id}/pedido":                              true, // RF-90, RN-21
	"POST /api/reposicion/asignar-proveedor":                     true,
	"GET /api/proveedores/{id}/productos":                        true,
	"POST /api/compras":                                          true,
	"POST /api/compras/revisar-costos":                           true,
	"POST /api/compras/boleta/leer":                              true,
	"POST /api/compras/boleta/confirmar":                         true,
	"GET /api/compras/boleta/lecturas/{id}":                      true,
	"GET /api/compras/boleta/estado":                             true, // RF-41, T-NUE-36
	"POST /api/compras/listas/leer":                              true,
	"POST /api/compras/listas/confirmar":                         true,
	"GET /api/compras/listas":                                    true, // RF-17, T-NUE-37
	"GET /api/compras/listas/comparar":                           true,
	"GET /api/proveedores/{id}":                                  true,
	"POST /api/proveedores":                                      true,
	"PUT /api/proveedores/{id}":                                  true,
	"PUT /api/proveedores/{id}/impuestos":                        true,
	"PUT /api/proveedores/{id}/pedido-minimo":                    true,
	"POST /api/proveedores/{id}/baja":                            true,
	"POST /api/proveedores/{id}/reactivar":                       true,
	"POST /api/catalogo/aumento":                                 true,
	"POST /api/catalogo/aumento/previsualizar":                   true,
	"POST /api/catalogo/precio-sugerido":                         true,
	"POST /api/catalogo/costo-con-impuestos":                     true,
	"GET /api/catalogo/impuestos-compra":                         true, // RF-92: lista de impuestos de compra, solo el Dueño
	"PUT /api/catalogo/impuestos-compra":                         true,
	"GET /api/productos/{id}/historial":                          true,
	"GET /api/catalogo/importar/starpos/config":                  true,
	"POST /api/catalogo/importar/starpos":                        true,
	"POST /api/catalogo/importar/starpos/previsualizar":          true,
	"POST /api/catalogo/importar/starpos/analizar":               true,
	"POST /api/catalogo/importar/starpos/exportar":               true,
	"GET /api/impresora/estado":                                  true, // RF-39: pruebas de impresora y cajón, solo el Dueño
	"POST /api/impresora/prueba":                                 true,
	"POST /api/impresora/cajon":                                  true,
	"GET /api/diagnostico":                                       true, // RNF-05: cómo está todo, solo el Dueño
	"POST /api/diagnostico/imprimir":                             true,
	"GET /api/balanza/plu/estado":                                true, // RF-03: estado del archivo de la balanza, solo el Dueño
	"POST /api/productos/importar":                               true, // RF-49: subir una lista (primer uso), solo el Dueño
	"GET /api/backups/frase":                                     true,
	"POST /api/backups/frase":                                    true,
	"POST /api/backups/prueba-restauracion":                      true,
	"POST /api/backups/{id}/restaurar/preparar":                  true, // recuperar una copia: solo el Dueño
	"POST /api/backups/restaurar/confirmar":                      true,
	"GET /api/backups/restauracion":                              true,
	"GET /api/cobros-recibidos/{id}/dudas":                       true, // RF-81, U-141: lo que hace dudar antes de facturar, solo el Dueño
	"POST /api/cobros-recibidos/{id}/facturar":                   true, // RF-81, T-NUE-101: facturar a mano, solo el Dueño
	"POST /api/transferencias-a-elegir/{pago}":                   true, // B-024 (ADR 0084, enmienda): elegir a qué cobro corresponde un pago, solo el Dueño
	"POST /api/fiscal/comprobantes/{id}/receptor":                true, // F-010 (ADR 0045, enmienda): el documento del cliente de una factura rechazada, solo el Dueño
	"GET /api/ofertas":                                           true,
	"GET /api/ofertas/{id}":                                      true,
	"POST /api/ofertas":                                          true,
	"PUT /api/ofertas/{id}":                                      true,
	"POST /api/ofertas/{id}/activar":                             true,
	"POST /api/ofertas/{id}/finalizar":                           true,
	"POST /api/ofertas/simular":                                  true,
	"GET /api/ofertas/alertas":                                   true,
	"GET /api/ofertas/salidas":                                   true, // RF-14: lo que salió de una oferta por categoría
	"POST /api/ofertas/{id}/salidas/vistas":                      true,
	"POST /api/ofertas/{id}/participantes/{producto_id}/aceptar": true, // RN-31: «Sumarlo», solo el Dueño
	"GET /api/ofertas/sugerencias":                               true,
	"POST /api/ofertas/sugerencias/aceptar":                      true,
	"GET /api/ofertas/{id}/resultado":                            true,
	"GET /api/ofertas/{id}/cartel":                               true, // RF-16, T-PC6-18: partes del cartel
	"GET /api/ofertas/carteles":                                  true, // RF-16, T-PC6-18: lote por ids o vigentes
	"GET /api/ofertas/carteles/colgados":                         true, // RF-16, propuesta 0134: «Sacá el cartel»
	"POST /api/ofertas/carteles/sacados":                         true,
	"POST /api/carteles/imprimir":                                true, // RF-16, T-PC6-18: cartel a la Epson por la cola
	"GET /api/carteles":                                          true, // RF-16, T-PC6-18: cola de carteles
	"POST /api/carteles/pdf":                                     true, // RF-16, T-PC6-18: hojas A4
	"POST /api/carteles/{id}/imprimir":                           true, // RF-16, T-PC6-18: reintentar
	"POST /api/carteles/{id}/descartar":                          true, // RF-16, T-PC6-18: descartar
	"GET /api/carteles/modelos":                                  true, // RF-16, T-DIS-14: modelos de cartel, solo el Dueño (ADR 0078)
	"GET /api/carteles/modelos/{id}":                             true,
	"POST /api/carteles/modelos/validar":                         true,
	"POST /api/carteles/modelos":                                 true,
	"POST /api/carteles/modelos/{id}/baja":                       true,
	"POST /api/carteles/modelos/{id}/prueba":                     true,
	"POST /api/carteles/modelos/prueba":                          true,
	"POST /api/carteles/modelos-fijos/prueba":                    true, // RF-16, ADR 0082: modelos de cartel del sistema
	"GET /api/carteles/modelos-fijos":                            true,
	"POST /api/carteles/modelos-fijos/{clave}/baja":              true,
	"POST /api/carteles/modelos-fijos/{clave}/restaurar":         true,
	"POST /api/carteles/modelo-predeterminado":                   true,
	"GET /api/ofertas/{id}/publicacion":                          true,
	"POST /api/ofertas/{id}/publicada":                           true,
	"POST /api/ofertas/publicacion":                              true, // RF-57, ADR 0089: pieza con varias ofertas
	"GET /api/ofertas/publicacion/disenos":                       true, // ADR 0089: diseños guardados
	"POST /api/ofertas/publicacion/disenos":                      true,
	"POST /api/ofertas/publicacion/disenos/{id}/baja":            true,
	"GET /api/cuentas-cobro/{id}/comisiones":                     true,
	"POST /api/cuentas-cobro/{id}/comisiones":                    true,
	"GET /api/informes/rentabilidad":                             true,
	"GET /api/informes/mapa-productos":                           true,
	"GET /api/productos/desactualizados":                         true,
	"GET /api/asistente/estado":                                  true,
	"POST /api/asistente/mensajes":                               true,
	"POST /api/asistente/cancelar":                               true,
	"POST /api/asistente/borradores/oferta":                      true, // RF-83, ADR 0089: borrador, nunca activa
	"POST /api/ofertas/publicacion/texto-ia":                     true, // RF-57, ADR 0089: texto propuesto por la IA
	"GET /api/asistente/conversaciones":                          true,
	"GET /api/asistente/conversaciones/{id}":                     true,
	"GET /api/grupos-precio":                                     true, // RF-93, T-DIS-23: grupos de precio, solo el Dueño (el Cajero ve el nombre en la ficha)
	"POST /api/grupos-precio":                                    true,
	"GET /api/grupos-precio/{id}":                                true,
	"PUT /api/grupos-precio/{id}":                                true,
	"DELETE /api/grupos-precio/{id}":                             true,
	"POST /api/grupos-precio/{id}/productos":                     true,
	"DELETE /api/grupos-precio/{id}/productos/{producto_id}":     true,
	// T-PC6-22 (ADR 0086): pendientes del rediseño de Productos, solo el Dueño.
	"GET /api/productos/para-revisar":        true,
	"GET /api/productos/{id}/resumen-ventas": true,
	"POST /api/productos/{id}/stock/inicial": true,
	"PUT /api/productos/{id}/stock-minimo":   true,
	"PUT /api/rubros/{id}/ajustes":           true,
	"DELETE /api/rubros/{id}":                true,
	"POST /api/grupos-precio/juntar":         true,
	"GET /api/grupos-precio/sugeridos":       true,
	"GET /api/grupos-precio/costo-nuevo":     true,

	// RF-11, T-NUE-102: lo facturado fuera del sistema, solo el Dueño.
	"GET /api/fiscal/cuits/{cuit}/facturado-externo":               true,
	"PUT /api/fiscal/cuits/{cuit}/facturado-externo/{mes}":         true,
	"POST /api/fiscal/cuits/{cuit}/facturado-externo/{mes}/borrar": true,
	"POST /api/fiscal/cuits/{cuit}/facturado-externo/nada":         true,
}

// Permitidas son los patrones que el Cajero sí puede usar. Una prueba recorre todos los
// patrones del servidor y falla si alguno no está en Vedadas ni acá: una ruta nueva
// obliga a decidir (el filtro de costos igual actúa sobre las permitidas).
var Permitidas = map[string]bool{
	// RF-100, fila 46: lo del sorteo que ve el Cajero (sin costos; el alcance lo controla el servicio).
	"GET /api/sorteos/en-marcha":                true,
	"GET /api/sorteos/{id}/cupones":             true,
	"POST /api/sorteos/{id}/cupones-gratis":     true,
	"POST /api/sorteos/cupones/{id}/reimprimir": true,

	// T-AND1-01: la entrada de celulares. Allí rige Celular (celular.go); la caja no registra estas rutas.
	"GET /sw.js":                       true,
	"GET /celular/{archivo}":           true,
	"POST /api/celular/vincular":       true,
	"GET /api/celular/sesion":          true,
	"GET /api/celular/personas":        true,
	"POST /api/celular/operador":       true,
	"POST /api/celular/operador/salir": true,
	// T-AND1-02, tanda 2: precio y alta desde el celular, Cajero y Dueño.
	"POST /api/celular/productos":                    true,
	"POST /api/celular/productos/{id}/precio":        true,
	"POST /api/celular/productos/{id}/precio-subido": true,
	// T-AND1-04: borradores y costos, solo Dueño y Encargado.
	"GET /api/celular/copia/catalogo":                true,
	"GET /api/celular/copia/ofertas":                 true,
	"GET /api/celular/copia/cuentas":                 true,
	"GET /api/celular/copia/clientes":                true,
	"GET /api/celular/ofertas":                       true,
	"GET /api/celular/ofertas/{id}":                  true,
	"POST /api/celular/ofertas/simular":              true,
	"POST /api/celular/ofertas":                      true,
	"PUT /api/celular/ofertas/{id}":                  true,
	"POST /api/celular/ofertas/{id}/descartar":       true,
	"GET /api/celular/proveedores":                   true,
	"GET /api/celular/pedidos":                       true,
	"GET /api/celular/pedidos/{id}":                  true,
	"POST /api/celular/pedidos":                      true,
	"PUT /api/celular/pedidos/{id}":                  true,
	"POST /api/celular/pedidos/{id}/descartar":       true,
	"GET /api/celular/pedidos/enviados":              true, // T-AND3-06
	"GET /api/celular/pedidos/{id}/recepcion":        true, // T-AND3-06
	"POST /api/celular/pedidos/{id}/recepcion":       true, // T-AND3-06
	"POST /api/celular/pedidos/{id}/recepcion/fotos": true, // T-AND3-06
	"GET /api/celular/productos/{id}/costos":         true,
	"POST /api/celular/costos-vistos":                true, // T-AND2-02
	"POST /api/celular/anotaciones":                  true, // T-AND2-05
	"GET /api/celular/tablero":                       true, // T-AND3-03
	"GET /api/celular/control-gondola":               true, // T-AND3-04
	"GET /api/celular/conteo":                        true, // T-AND3-05
	"GET /api/celular/conteo/productos/{id}":         true, // T-AND3-05
	"POST /api/celular/conteo/renglones":             true, // T-AND3-05
	"POST /api/celular/conteo/{id}/aplicar":          true, // T-AND3-05
	"POST /api/celular/conteo/{id}/descartar":        true, // T-AND3-05
	"POST /api/celular/productos/{id}/foto":          true, // T-AND3-01
	"GET /api/celular/copia/compras":                 true, // T-AND2-03: el permiso (RF-94) lo mira el servicio
	"POST /api/celular/compras/{id}/fotos":           true,
	// Tanda 4: vender desde el celular.
	"GET /api/celular/caja":                  true,
	"GET /api/celular/cuentas-cobro":         true,
	"GET /api/celular/ventas/{id}":           true,
	"POST /api/celular/ventas/{id}/imprimir": true,
	// T-AND2-04: ventas sin sistema. Pasarlas pide el PIN del Dueño (RN-21).
	"POST /api/celular/ventas-sin-sistema/revisar":   true,
	"POST /api/celular/ventas-sin-sistema/pasar":     true,
	"PUT /api/celular/ventas-sin-sistema/pendientes": true,
	"GET /api/caja/ventas-en-celulares":              true, // el aviso del Cierre Z (RN-28.9)
	// Tanda 5: el pago de una deuda, tras un corte.
	"GET /api/celular/pagos-cuenta/{clave_solicitud}": true,
	// Mermas (RF-51): el Cajero registra y ve las bajas; los costos los omite el manejador (RN-24).
	"POST /api/mermas":                                      true,
	"GET /api/mermas":                                       true,
	"GET /api/mermas/vista-previa":                          true,
	"GET /api/faltantes":                                    true, // RF-18, T-NUE-136: «Se acabó», cualquier operador
	"POST /api/productos/{id}/faltante":                     true,
	"DELETE /api/productos/{id}/faltante":                   true,
	"GET /api/etiquetas/modelos":                            true, // RF-15, T-PC6-21: el Cajero ve e imprime con modelos (D4)
	"GET /api/etiquetas/modelos/{id}":                       true,
	"GET /api/etiquetas/datos":                              true,
	"POST /api/etiquetas/imprimir-modelo":                   true,
	"GET /api/salud/avisos":                                 true,
	"GET /api/notas-turno":                                  true,
	"GET /api/visor/ticket":                                 true,
	"POST /api/notas-turno":                                 true,
	"POST /api/notas-turno/{id}/hecha":                      true,
	"GET /api/backups":                                      true,
	"POST /api/backups":                                     true, // copia a mano, con PIN del Dueño
	"GET /api/backups/drive":                                true,
	"POST /api/backups/drive/conectar":                      true,
	"POST /api/backups/drive/conectar/cancelar":             true,
	"POST /api/backups/drive/desconectar":                   true,
	"POST /api/backups/{id}/reintentar":                     true,
	"POST /api/balanza/plu/exportar":                        true,
	"GET /api/caja/busqueda":                                true,
	"GET /api/caja/ofertas/aviso":                           true,
	"POST /api/caja/ofertas/aviso/mostrado":                 true,
	"POST /api/caja/ofertas/aviso/aceptado":                 true,
	"POST /api/caja/cajon/abrir":                            true,
	"GET /api/caja/cierres":                                 true,
	"POST /api/caja/cierres/{id}/reimprimir":                true,
	"GET /api/caja/ultimo-cierre":                           true,
	"GET /api/caja/consultor":                               true,
	"GET /api/caja/consultor/{codigo}":                      true,
	"GET /api/caja/espera":                                  true,
	"POST /api/caja/espera/{id}/retomar":                    true,
	"GET /api/caja/features":                                true,
	"POST /api/caja/movimientos":                            true,
	"GET /api/impresora/avisos":                             true, // RF-39, RF-47: lo mismo que ya le llega por /ws, solo de su caja
	"GET /api/caja/panel":                                   true,
	"GET /api/caja/recargos-cuotas":                         true, // RF-53: la caja ve el recargo que fijó el Dueño
	"POST /api/caja/senas-envases/devolucion":               true,
	"GET /api/caja/teclado":                                 true,
	"GET /api/caja/ticket":                                  true,
	"POST /api/caja/ticket/ajustes":                         true,
	"POST /api/caja/ticket/ajustes/previa":                  true,
	"GET /api/caja/ticket/aptitud-cobro":                    true,
	"POST /api/caja/ticket/cancelar":                        true,
	"GET /api/caja/tickets-celular":                         true, // T-AND1-02: lo que traba el cierre
	"POST /api/caja/tickets-celular/{venta_id}/cancelar":    true, // T-AND1-02: sin PIN, como F11
	"POST /api/caja/ticket/cobro-partes/devolver":           true, // RN-21: pide el PIN del Dueño
	"GET /api/caja/devoluciones-tramo":                      true,
	"POST /api/caja/devoluciones-tramo/{id}/reintentar":     true,
	"POST /api/caja/devoluciones-tramo/{id}/hecha":          true,
	"POST /api/caja/devoluciones-tramo/{id}/no-salio":       true,
	"POST /api/caja/ticket/cliente":                         true,
	"POST /api/caja/ticket/cobrar":                          true,
	"POST /api/caja/ticket/cobro-point":                     true,
	"GET /api/caja/ticket/cobro-qr":                         true,
	"POST /api/caja/ticket/cobro-qr":                        true,
	"POST /api/caja/ticket/cobro-qr/cancelar":               true,
	"POST /api/caja/ticket/cobro-qr/entendido":              true,
	"POST /api/caja/ticket/cobro-qr/manual":                 true,
	"POST /api/caja/ticket/cobro-qr/verificar":              true,
	"POST /api/caja/ticket/cobro-transferencia":             true,
	"POST /api/caja/ticket/cobro-transferencia/confirmar":   true,
	"GET /api/caja/ticket/codigo/{codigo}":                  true,
	"POST /api/caja/ticket/escanear":                        true,
	"POST /api/caja/ticket/espera":                          true,
	"PUT /api/caja/ticket/factura":                          true,
	"POST /api/caja/ticket/items/{id}/quitar":               true,
	"POST /api/caja/ticket/items/{id}/sumar":                true,
	"POST /api/caja/ticket/items/{id}/supr":                 true,
	"POST /api/caja/ticket/pesables":                        true,
	"POST /api/caja/ticket/producto-rapido":                 true,
	"POST /api/caja/ticket/productos":                       true,
	"POST /api/caja/ticket/reimprimir-ultimo":               true,
	"POST /api/caja/ticket/senas-envases":                   true,
	"GET /api/caja/turno":                                   true,
	"POST /api/caja/turno/apertura":                         true,
	"POST /api/caja/turno/cierre-x":                         true,
	"POST /api/caja/turno/cierre-z":                         true,
	"POST /api/caja/turno/cierre-z/previa":                  true,
	"POST /api/caja/turno/efectivo-en-cajon":                true, // con PIN del Dueño (T-NUE-21)
	"GET /api/caja/turno/mas-usados":                        true,
	"GET /api/catalogo/ean/{codigo}":                        true,
	"GET /api/categorias":                                   true,
	"POST /api/categorias":                                  true,
	"GET /api/categorias/{id}":                              true,
	"PUT /api/categorias/{id}":                              true,
	"GET /api/clientes":                                     true,
	"POST /api/clientes":                                    true,
	"GET /api/clientes/deudores":                            true,
	"GET /api/clientes/{id}":                                true,
	"PUT /api/clientes/{id}":                                true,
	"GET /api/clientes/{id}/aptitud-cobro-cc":               true,
	"GET /api/clientes/{id}/movimientos":                    true,
	"POST /api/clientes/{id}/pagos":                         true,
	"POST /api/clientes/{id}/deuda-inicial":                 true, // con el PIN del Dueño (RN-21)
	"GET /api/clientes/{id}/cobro-previa":                   true,
	"GET /api/clientes/{id}/pagos/{pago_id}":                true,
	"POST /api/clientes/{id}/pagos/{pago_id}/imprimir":      true,
	"POST /api/clientes/{id}/pagos/{pago_id}/anular":        true, // con el PIN del Dueño (RN-21)
	"POST /api/clientes/deudores/imprimir":                  true,
	"GET /api/clientes/transferencias":                      true,
	"GET /api/clientes/{id}/transferencia":                  true,
	"POST /api/clientes/{id}/transferencia":                 true,
	"POST /api/clientes/{id}/transferencia/{eid}/confirmar": true,
	"POST /api/clientes/{id}/transferencia/{eid}/cancelar":  true,
	"POST /api/clientes/{id}/transferencia/{eid}/revisar":   true,

	// Cobro de cuenta con QR (ADR 0128).
	"GET /api/clientes/cobros-integrados":                     true,
	"GET /api/clientes/{id}/cobro-integrado":                  true,
	"POST /api/clientes/{id}/cobro-integrado":                 true,
	"POST /api/clientes/{id}/cobro-integrado/{iid}/verificar": true,
	"POST /api/clientes/{id}/cobro-integrado/{iid}/cancelar":  true,
	"POST /api/clientes/{id}/cobro-integrado/{iid}/manual":    true,
	"POST /api/clientes/{id}/cobro-integrado/{iid}/visto":     true,
	"POST /api/clientes/{id}/cobro-integrado/{iid}/anotar":    true, // con el PIN del Dueño (RN-21)
	"POST /api/clientes/{id}/cobro-integrado/{iid}/unir":      true, // con el PIN del Dueño (RN-21)
	"POST /api/clientes/{id}/cobro-integrado/{iid}/devuelto":  true, // con el PIN del Dueño (RN-21)

	"POST /api/clientes/{id}/reactivar":                     true,
	"GET /api/cobros-recibidos":                             true,
	"GET /api/cobros-recibidos/cierre-z":                    true,
	"POST /api/cobros-recibidos/actualizar":                 true,
	"POST /api/cobros-recibidos/{id}/no-es-venta":           true,
	"POST /api/cobros-recibidos/{id}/volver-a-revisar":      true,
	"GET /api/transferencias-a-elegir":                      true,
	"DELETE /api/codigos/{codigo}":                          true,
	"PUT /api/codigos/{codigo}":                             true,
	"POST /api/dueno/pin":                                   true, // el primer PIN, antes de emparejar
	"GET /api/primer-uso":                                   true,
	"POST /api/primer-uso/terminado":                        true,
	"GET /api/configuracion":                                true,
	"POST /api/configuracion/atajos/restaurar":              true,
	"GET /api/configuracion/fiado/limite":                   true, // RF-71: el Cajero ve el límite que se le propone
	"PUT /api/configuracion/fiado/limite":                   true, // con PIN del Dueño
	"GET /api/configuracion/genericos":                      true,
	"POST /api/configuracion/genericos":                     true,
	"PUT /api/configuracion/genericos/{codigo}":             true,
	"POST /api/configuracion/genericos/{codigo}/baja":       true,
	"POST /api/configuracion/pin-dueno":                     true,
	"PUT /api/configuracion/{seccion}":                      true,
	"GET /api/cuentas-cobro":                                true,
	"POST /api/cuentas-cobro":                               true,
	"PUT /api/cuentas-cobro/{id}":                           true,
	"POST /api/cuentas-cobro/{id}/baja":                     true,
	"PUT /api/cuentas-cobro/{id}/cobros":                    true,
	"PUT /api/cuentas-cobro/{id}/facturacion":               true,
	"POST /api/cuentas-cobro/{id}/mp":                       true,
	"PUT /api/cuentas-cobro/{id}/mp/caja":                   true,
	"GET /api/cuentas-cobro/{id}/mp/cajas":                  true,
	"POST /api/cuentas-cobro/{id}/mp/quitar":                true,
	"GET /api/cuentas-cobro/{id}/mp/sucursales":             true,
	"PUT /api/cuentas-cobro/{id}/mp/terminal":               true,
	"GET /api/cuentas-cobro/{id}/mp/terminales":             true,
	"POST /api/cuentas-cobro/{id}/mp/verificar":             true,
	"POST /api/cuentas-cobro/{id}/reactivar":                true,
	"GET /api/etiquetas":                                    true,
	"POST /api/etiquetas":                                   true,
	"POST /api/etiquetas/imprimir":                          true,
	"POST /api/etiquetas/{id}/descartar":                    true,
	"POST /api/fiscal/cobros-recibidos/{id}/nota-credito":   true,
	"POST /api/fiscal/comprobantes/{id}/nota-credito":       true, // pide el PIN del Dueño (ADR 0109)
	"GET /api/fiscal/comprobantes":                          true,
	"POST /api/fiscal/comprobantes/{id}/descartar":          true,
	"POST /api/fiscal/comprobantes/{id}/destrabar":          true,
	"PUT /api/fiscal/comprobantes/{id}/entrega":             true,
	"POST /api/fiscal/comprobantes/{id}/reenviar":           true,
	"GET /api/fiscal/condiciones-iva":                       true,
	"GET /api/fiscal/pendientes":                            true,
	"POST /api/fiscal/pendientes/{id}/reintentar":           true,
	"GET /api/fiscal/tope":                                  true,
	"PUT /api/ia/clave":                                     true,
	"POST /api/ia/clave/borrar":                             true,
	"GET /api/ia/estado":                                    true,
	"GET /api/ia/modelos":                                   true, // T-NUE-156: no sale a la red
	"PUT /api/ia/modelos":                                   true, // pide el PIN del Dueño, como la clave
	"GET /api/informes/ventas":                              true,
	"GET /api/informes/ventas/hora-pico":                    true,
	"GET /api/informes/ventas.csv":                          true,
	"POST /api/informes/ventas/imprimir":                    true,
	"GET /api/operador":                                     true,
	"POST /api/operador":                                    true,
	"POST /api/operador/salir":                              true,
	"GET /api/productos":                                    true,
	"POST /api/productos":                                   true,
	"GET /api/productos/total":                              true,
	"GET /api/productos/marcas":                             true,
	"GET /api/productos/{id}/historial-precios":             true, // solo precio de venta, sin costos (RN-24)
	"GET /api/productos/{id}/ventas-resumen":                true,
	"GET /api/productos/{id}":                               true,
	"PUT /api/productos/{id}":                               true,
	"PUT /api/productos/{id}/vencimiento":                   true,
	"POST /api/productos/{id}/foto":                         true,
	"GET /api/productos/{id}/foto":                          true,
	"DELETE /api/productos/{id}/foto":                       true,
	"POST /api/productos/{id}/baja":                         true,
	"GET /api/productos/{id}/codigos":                       true,
	"POST /api/productos/{id}/codigos":                      true,
	"GET /api/proveedores":                                  true,
	"GET /api/rubros":                                       true,
	"GET /api/rubros/resumen":                               true, // T-PC6-22: color, botón y cantidad, sin costos
	"GET /api/caja/consultor/{codigo}/extra":                true, // T-PC6-22: el Cajero ya ve el stock con Alt+S
	"POST /api/rubros":                                      true,
	"GET /api/rubros/{id}":                                  true,
	"PUT /api/rubros/{id}":                                  true,
	"GET /api/sesion":                                       true,
	"POST /api/sesion/emparejar":                            true,
	"GET /api/usuarios":                                     true,
	"POST /api/usuarios":                                    true,
	"POST /api/usuarios/{id}/baja":                          true,
	"POST /api/usuarios/{id}/pin":                           true,
	"POST /api/usuarios/{id}/desbloquear":                   true, // con PIN del Dueño
	"POST /api/usuarios/{id}/reactivar":                     true, // con PIN del Dueño
	"GET /api/usuarios/{id}/permisos":                       true, // RN-21: la caja sabe si pedir el PIN
	"PUT /api/usuarios/{id}/permisos":                       true, // con PIN del Dueño
	"GET /api/ventas":                                       true,
	"GET /api/ventas/{id}":                                  true,
	"POST /api/ventas/{id}/comprobantes/{cid}/imprimir":     true,
	"POST /api/ventas/{id}/comprobantes/{cid}/nota-credito": true, // pide el PIN del Dueño (ADR 0093)
	"GET /api/ventas/{id}/factura-de-nuevo":                 true, // a nombre de quién saldría, con el documento enmascarado
	"POST /api/ventas/{id}/factura-de-nuevo":                true, // pide el PIN del Dueño (ADR 0109)
	"POST /api/ventas/{id}/descartar":                       true,
	"POST /api/ventas/{id}/recuperar":                       true, // deshace su propio descarte
	"POST /api/ventas/{id}/devoluciones":                    true,
	"POST /api/ventas/{id}/devoluciones/previa":             true,
	"POST /api/ventas/{id}/reimprimir":                      true,
	"PUT /api/ventas/{id}/nota":                             true,
	"PUT /api/ventas/{id}/sena":                             true,
	"POST /api/ventas/{id}/items/{item_id}/restaurar":       true,
	"GET /assets/":                                          true,
	"GET /salud":                                            true,
	"GET /ws":                                               true,
	"GET /{$}":                                              true,
}
