# Rutas del servidor

GENERADO, no editar a mano. Se regenera con `python3 scripts/documentacion/generar.py`.
518 rutas, ordenadas por ruta. Ejemplo: `grep '/api/clientes' docs/sistema/generado/rutas.md`.
«Quién» sale de `backend/internal/shared/permisos/rutas.go` y de `backend/internal/shared/sesion/http.go`. «Sin sesión» es que no pide pantalla emparejada.
«Celular» sale de `backend/internal/shared/permisos/celular.go`: qué se le pide a un celular; con «-» no se le atiende.
No dice si además se pide el PIN: eso lo decide cada manejador o su servicio.

| Ruta | Método | Quién | Celular | Módulo | Manejador (archivo y función) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| /api/asistente/borradores/oferta | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/borrador_asistente.go borradorConProductos |
| /api/asistente/cancelar | POST | solo Dueño | solo Dueño | compras_ia | backend/internal/compras_ia/adaptadores/http/asistente.go cancelar |
| /api/asistente/conversaciones | GET | solo Dueño | solo Dueño | compras_ia | backend/internal/compras_ia/adaptadores/http/asistente.go conversaciones |
| /api/asistente/conversaciones/{id} | GET | solo Dueño | solo Dueño | compras_ia | backend/internal/compras_ia/adaptadores/http/asistente.go conversacion |
| /api/asistente/estado | GET | solo Dueño | solo Dueño | compras_ia | backend/internal/compras_ia/adaptadores/http/asistente.go estado |
| /api/asistente/mensajes | POST | solo Dueño | solo Dueño | compras_ia | backend/internal/compras_ia/adaptadores/http/asistente.go mensajes |
| /api/auditoria | GET | solo Dueño | - | shared | backend/internal/shared/auditoria/http.go Rutas (en el registro) |
| /api/auditoria.csv | GET | solo Dueño | - | shared | backend/internal/shared/auditoria/http.go Rutas (en el registro) |
| /api/auditoria/filtros | GET | solo Dueño | - | shared | backend/internal/shared/auditoria/http.go Rutas (en el registro) |
| /api/backups | GET | Cajero y Dueño | - | backups | backend/internal/backups/adaptadores/http/rutas.go listar |
| /api/backups | POST | Cajero y Dueño | - | backups | backend/internal/backups/adaptadores/http/rutas.go copiarAhora |
| /api/backups/drive | GET | Cajero y Dueño | - | backups | backend/internal/backups/adaptadores/http/rutas.go estado |
| /api/backups/drive/conectar | POST | Cajero y Dueño | - | backups | backend/internal/backups/adaptadores/http/rutas.go conectar |
| /api/backups/drive/conectar/cancelar | POST | Cajero y Dueño | - | backups | backend/internal/backups/adaptadores/http/rutas.go cancelar |
| /api/backups/drive/desconectar | POST | Cajero y Dueño | - | backups | backend/internal/backups/adaptadores/http/rutas.go desconectar |
| /api/backups/frase | GET | solo Dueño | - | backups | backend/internal/backups/adaptadores/http/rutas.go estadoFrase |
| /api/backups/frase | POST | solo Dueño | - | backups | backend/internal/backups/adaptadores/http/rutas.go cargarFrase |
| /api/backups/prueba-restauracion | POST | solo Dueño | - | backups | backend/internal/backups/adaptadores/http/rutas.go pruebaRestauracion |
| /api/backups/restauracion | GET | solo Dueño | - | cmd | backend/cmd/server/restaurarpantalla.go resultado |
| /api/backups/restaurar/confirmar | POST | solo Dueño | - | cmd | backend/cmd/server/restaurarpantalla.go confirmar |
| /api/backups/{id}/reintentar | POST | Cajero y Dueño | - | backups | backend/internal/backups/adaptadores/http/rutas.go reintentar |
| /api/backups/{id}/restaurar/preparar | POST | solo Dueño | - | cmd | backend/cmd/server/restaurarpantalla.go preparar |
| /api/balanza/plu/estado | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/balanza.go estadoPLU |
| /api/balanza/plu/exportar | POST | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/balanza.go exportarPLU |
| /api/caja/busqueda | GET | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/busqueda.go buscar |
| /api/caja/cajon/abrir | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/ajustes.go abrirCajon |
| /api/caja/cierres | GET | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/caja.go listarCierres |
| /api/caja/cierres/{id}/reimprimir | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/caja.go reimprimirCierre |
| /api/caja/cierres/{id}/resumen-diario | GET | solo Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/salud.go resumenDiario |
| /api/caja/consultor | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/busqueda.go consultorPorNombre |
| /api/caja/consultor/{codigo} | GET | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/busqueda.go consultor |
| /api/caja/consultor/{codigo}/extra | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/busqueda.go consultorExtra |
| /api/caja/devoluciones-tramo | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/devolver_partes.go devolucionesPartes |
| /api/caja/devoluciones-tramo/{id}/hecha | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/devolver_partes.go operarDevolucionParte |
| /api/caja/devoluciones-tramo/{id}/no-salio | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/devolver_partes.go devolucionNoSalio |
| /api/caja/devoluciones-tramo/{id}/reintentar | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/devolver_partes.go operarDevolucionParte |
| /api/caja/espera | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/espera.go listarEspera |
| /api/caja/espera/{id}/retomar | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/espera.go retomarEspera |
| /api/caja/features | GET | Cajero y Dueño | - | shared | backend/internal/shared/flags/http.go Rutas (en el registro) |
| /api/caja/movimientos | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/caja.go registrarMovimiento |
| /api/caja/ofertas/aviso | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/ofertas.go avisoOferta |
| /api/caja/ofertas/aviso/aceptado | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/ofertas.go marcarAviso |
| /api/caja/ofertas/aviso/mostrado | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/ofertas.go marcarAviso |
| /api/caja/panel | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/ticket.go panel |
| /api/caja/recargos-cuotas | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/rutas.go recargosCuotas |
| /api/caja/senas-envases/devolucion | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/devoluciones.go devolverSenaEnvase |
| /api/caja/teclado | GET | Cajero y Dueño | - | shared | backend/internal/shared/atajos/http.go Rutas (en el registro) |
| /api/caja/ticket | GET | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/ticket.go verTicket |
| /api/caja/ticket/ajustes | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/ajustes.go agregarAjuste |
| /api/caja/ticket/ajustes/previa | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/ajustes.go previaAjuste |
| /api/caja/ticket/aptitud-cobro | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/aptitud_cobro.go aptitudCobro |
| /api/caja/ticket/cancelar | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/cobro.go cancelar |
| /api/caja/ticket/cliente | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/ticket.go asignarCliente |
| /api/caja/ticket/cobrar | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/cobro.go cobrar |
| /api/caja/ticket/cobro-partes/devolver | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/devolver_partes.go devolverPartes |
| /api/caja/ticket/cobro-point | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/cobro_qr.go iniciarCobroPoint |
| /api/caja/ticket/cobro-qr | GET | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/cobro_qr.go verCobroQR |
| /api/caja/ticket/cobro-qr | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/cobro_qr.go iniciarCobroQR |
| /api/caja/ticket/cobro-qr/cancelar | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/cobro_qr.go operarCobroQR |
| /api/caja/ticket/cobro-qr/entendido | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/cobro_qr.go entenderPagoQR |
| /api/caja/ticket/cobro-qr/manual | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/cobro_qr.go operarCobroQR |
| /api/caja/ticket/cobro-qr/verificar | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/cobro_qr.go operarCobroQR |
| /api/caja/ticket/cobro-transferencia | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/cobro_qr.go iniciarCobroTransferencia |
| /api/caja/ticket/cobro-transferencia/confirmar | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/cobro_qr.go confirmarTransferencia |
| /api/caja/ticket/codigo/{codigo} | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/ticket.go consultarCodigo |
| /api/caja/ticket/escanear | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/ticket.go escanear |
| /api/caja/ticket/espera | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/espera.go pausarTicket |
| /api/caja/ticket/factura | PUT | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/ticket.go alternarFactura |
| /api/caja/ticket/items/{id}/quitar | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/ticket.go quitarItem |
| /api/caja/ticket/items/{id}/sumar | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/ticket.go sumarItem |
| /api/caja/ticket/items/{id}/supr | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/ticket.go suprimirItem |
| /api/caja/ticket/pesables | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/ticket.go agregarPesable |
| /api/caja/ticket/producto-rapido | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/ticket.go productoRapido |
| /api/caja/ticket/productos | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/ticket.go agregarProducto |
| /api/caja/ticket/reimprimir-ultimo | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/reimpresion.go reimprimirUltimo |
| /api/caja/ticket/senas-envases | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/ajustes.go agregarSenaOEnvase |
| /api/caja/tickets-celular | GET | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/caja.go ticketsCelular |
| /api/caja/tickets-celular/{venta_id}/cancelar | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/cobro.go cancelarCelular |
| /api/caja/turno | GET | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/turno.go verTurno |
| /api/caja/turno/apertura | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/turno.go abrirTurno |
| /api/caja/turno/aviso-retiro | GET | solo Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/turno.go avisoRetiro |
| /api/caja/turno/cierre-x | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/caja.go cierreX |
| /api/caja/turno/cierre-z | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/caja.go cierreZ |
| /api/caja/turno/cierre-z/previa | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/caja.go previaZ |
| /api/caja/turno/efectivo-en-cajon | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/turno.go efectivoEnCajon |
| /api/caja/turno/mas-usados | GET | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/turno.go masUsados |
| /api/caja/ultimo-cierre | GET | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/caja.go ultimoCierre |
| /api/caja/ventas-en-celulares | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/contingencia.go ventasEnCelulares |
| /api/carteles | GET | solo Dueño | Dueño o Encargado | ofertas | backend/internal/ofertas/adaptadores/http/carteles.go listarCarteles |
| /api/carteles/imprimir | POST | solo Dueño | Dueño o Encargado | ofertas | backend/internal/ofertas/adaptadores/http/carteles.go imprimirCartel |
| /api/carteles/modelo-predeterminado | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/modelos_fijos.go predeterminarModeloCartel |
| /api/carteles/modelos | GET | solo Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/modelos_cartel.go listarModelosCartel |
| /api/carteles/modelos | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_cartel.go subirModeloCartel |
| /api/carteles/modelos-fijos | GET | solo Dueño | solo Dueño | ofertas | backend/internal/ofertas/adaptadores/http/modelos_fijos.go modelosFijos |
| /api/carteles/modelos-fijos/prueba | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_cartel.go pruebaCartelFijo |
| /api/carteles/modelos-fijos/{clave}/baja | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/modelos_fijos.go eliminarModeloFijo |
| /api/carteles/modelos-fijos/{clave}/restaurar | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/modelos_fijos.go restaurarModeloFijo |
| /api/carteles/modelos/prueba | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_cartel.go pruebaCartelSVG |
| /api/carteles/modelos/validar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_cartel.go validarModeloCartel |
| /api/carteles/modelos/{id} | GET | solo Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/modelos_cartel.go verModeloCartel |
| /api/carteles/modelos/{id}/baja | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_cartel.go bajaModeloCartel |
| /api/carteles/modelos/{id}/prueba | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_cartel.go pruebaModeloCartel |
| /api/carteles/pdf | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/carteles.go cartelesPDF |
| /api/carteles/{id}/descartar | POST | solo Dueño | Dueño o Encargado | ofertas | backend/internal/ofertas/adaptadores/http/carteles.go descartarCartel |
| /api/carteles/{id}/imprimir | POST | solo Dueño | Dueño o Encargado | ofertas | backend/internal/ofertas/adaptadores/http/carteles.go reintentarCartel |
| /api/catalogo/aumento | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/aumento.go aplicarAumento |
| /api/catalogo/aumento/previsualizar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/aumento.go previsualizarAumento |
| /api/catalogo/categorizacion/aplicar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/categorizacion.go aplicarCategorizacion |
| /api/catalogo/costo-con-impuestos | POST | solo Dueño | Dueño o Encargado | catalogo | backend/internal/catalogo/adaptadores/http/impuestos.go costoConImpuestos |
| /api/catalogo/ean/{codigo} | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/ean.go consultarEAN |
| /api/catalogo/ean/{codigo}/foto-sugerida | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/ean.go verFotoSugerida |
| /api/catalogo/importar/starpos | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/importador.go importarStarPOS |
| /api/catalogo/importar/starpos/analizar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/importador.go analizarImportacionStarPOS |
| /api/catalogo/importar/starpos/config | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/importador.go configImportadorStarPOS |
| /api/catalogo/importar/starpos/exportar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/importador.go exportarResumenStarPOS |
| /api/catalogo/importar/starpos/previsualizar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/importador.go previsualizarImportacionStarPOS |
| /api/catalogo/impuestos-compra | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/impuestos_compra.go RutasImpuestosCompra (en el registro) |
| /api/catalogo/impuestos-compra | PUT | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/impuestos_compra.go RutasImpuestosCompra (en el registro) |
| /api/catalogo/precio-sugerido | POST | solo Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/aumento.go precioSugerido |
| /api/categorias | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/rubros.go listarCategorias |
| /api/categorias | POST | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/rubros.go crearCategoria |
| /api/categorias/{id} | GET | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/rubros.go verCategoria |
| /api/categorias/{id} | PUT | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/rubros.go modificarCategoria |
| /api/categorias/{id}/baja | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/rubros.go bajaCategoria |
| /api/categorias/{id}/reactivar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/rubros.go reactivarCategoria |
| /api/celular/anotaciones | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/anotaciones.go subirAnotaciones |
| /api/celular/caja | GET | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/celular.go cajaCelular |
| /api/celular/compras/{id}/fotos | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/encargo.go subirFotoCompra |
| /api/celular/conteo | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/conteo.go ver |
| /api/celular/conteo/productos/{id} | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/conteo.go producto |
| /api/celular/conteo/renglones | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/conteo.go anotar |
| /api/celular/conteo/{id}/aplicar | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/conteo.go aplicar |
| /api/celular/conteo/{id}/descartar | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/conteo.go descartar |
| /api/celular/control-gondola | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/control_gondola.go paraControlar |
| /api/celular/copia/catalogo | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/copia.go copiaCatalogo |
| /api/celular/copia/clientes | GET | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/celular.go copiaClientes |
| /api/celular/copia/compras | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/encargo.go misCompras |
| /api/celular/copia/cuentas | GET | Cajero y Dueño | con operador | pagos | backend/internal/pagos/adaptadores/http/celular.go copiaCuentas |
| /api/celular/copia/ofertas | GET | Cajero y Dueño | con operador | ofertas | backend/internal/ofertas/adaptadores/http/copia.go copiaOfertas |
| /api/celular/costos-vistos | POST | Cajero y Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/borradores_celular.go guardarCostoVisto |
| /api/celular/cuentas-cobro | GET | Cajero y Dueño | con operador | pagos | backend/internal/pagos/adaptadores/http/celular.go RutasCelular (en el registro) |
| /api/celular/ofertas | GET | Cajero y Dueño | Dueño o Encargado | ofertas | backend/internal/ofertas/adaptadores/http/celular.go borradores |
| /api/celular/ofertas | POST | Cajero y Dueño | Dueño o Encargado | ofertas | backend/internal/ofertas/adaptadores/http/celular.go crearBorrador |
| /api/celular/ofertas/simular | POST | Cajero y Dueño | Dueño o Encargado | ofertas | backend/internal/ofertas/adaptadores/http/celular.go simularBorrador |
| /api/celular/ofertas/{id} | GET | Cajero y Dueño | Dueño o Encargado | ofertas | backend/internal/ofertas/adaptadores/http/celular.go borrador |
| /api/celular/ofertas/{id} | PUT | Cajero y Dueño | Dueño o Encargado | ofertas | backend/internal/ofertas/adaptadores/http/celular.go modificarBorrador |
| /api/celular/ofertas/{id}/descartar | POST | Cajero y Dueño | Dueño o Encargado | ofertas | backend/internal/ofertas/adaptadores/http/celular.go descartarBorrador |
| /api/celular/operador | POST | Cajero y Dueño | vinculado | shared | backend/internal/shared/sesion/celular_http.go entrar |
| /api/celular/operador/salir | POST | Cajero y Dueño | vinculado | shared | backend/internal/shared/sesion/celular_http.go salir |
| /api/celular/pagos-cuenta/{clave_solicitud} | GET | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/celular.go pagoCuentaPorClave |
| /api/celular/pedidos | GET | Cajero y Dueño | Dueño o Encargado | catalogo | backend/internal/catalogo/adaptadores/http/borradores_celular.go pedidosCelular |
| /api/celular/pedidos | POST | Cajero y Dueño | Dueño o Encargado | catalogo | backend/internal/catalogo/adaptadores/http/borradores_celular.go crearPedidoCelular |
| /api/celular/pedidos/enviados | GET | Cajero y Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/recepcion.go pedidosPorRecibir |
| /api/celular/pedidos/{id} | GET | Cajero y Dueño | Dueño o Encargado | catalogo | backend/internal/catalogo/adaptadores/http/borradores_celular.go pedidoCelular |
| /api/celular/pedidos/{id} | PUT | Cajero y Dueño | Dueño o Encargado | catalogo | backend/internal/catalogo/adaptadores/http/borradores_celular.go modificarPedidoCelular |
| /api/celular/pedidos/{id}/descartar | POST | Cajero y Dueño | Dueño o Encargado | catalogo | backend/internal/catalogo/adaptadores/http/borradores_celular.go descartarPedidoCelular |
| /api/celular/pedidos/{id}/recepcion | GET | Cajero y Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/recepcion.go pedidoPorRecibir |
| /api/celular/pedidos/{id}/recepcion | POST | Cajero y Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/recepcion.go recibirPedido |
| /api/celular/pedidos/{id}/recepcion/fotos | POST | Cajero y Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/recepcion.go subirFotoRemito |
| /api/celular/personas | GET | Cajero y Dueño | vinculado | shared | backend/internal/shared/sesion/celular_http.go personas |
| /api/celular/productos | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/celular.go altaCelular |
| /api/celular/productos/{id}/costos | GET | Cajero y Dueño | Dueño o Encargado | catalogo | backend/internal/catalogo/adaptadores/http/borradores_celular.go costosCelular |
| /api/celular/productos/{id}/foto | POST | Cajero y Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/fotos.go subirFotoCelular |
| /api/celular/productos/{id}/precio | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/celular.go precioCelular |
| /api/celular/productos/{id}/precio-subido | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/celular.go precioSubido |
| /api/celular/proveedores | GET | Cajero y Dueño | Dueño o Encargado | catalogo | backend/internal/catalogo/adaptadores/http/borradores_celular.go proveedoresCelular |
| /api/celular/sesion | GET | Cajero y Dueño | vinculado | shared | backend/internal/shared/sesion/celular_http.go sesion |
| /api/celular/tablero | GET | Cajero y Dueño | solo Dueño | contabilidad | backend/internal/contabilidad/adaptadores/http/tablero.go tablero |
| /api/celular/ventas-sin-sistema/pasar | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/contingencia.go pasarSinSistema |
| /api/celular/ventas-sin-sistema/pendientes | PUT | Cajero y Dueño | vinculado | pos | backend/internal/pos/adaptadores/http/contingencia.go pendientesSinSistema |
| /api/celular/ventas-sin-sistema/revisar | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/contingencia.go revisarSinSistema |
| /api/celular/ventas/{id} | GET | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/celular.go ventaCelular |
| /api/celular/ventas/{id}/imprimir | POST | Cajero y Dueño | con operador | pos | backend/internal/pos/adaptadores/http/celular.go imprimirVentaCelular |
| /api/celular/vincular | POST | Cajero y Dueño | sin vincular | shared | backend/internal/shared/sesion/celular_http.go vincular |
| /api/clientes | GET | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go listarClientes |
| /api/clientes | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go crearCliente |
| /api/clientes/cobros-integrados | GET | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/cobro_integrado.go listarCobrosIntegrados |
| /api/clientes/deudores | GET | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go listarDeudores |
| /api/clientes/deudores/imprimir | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go imprimirDeudores |
| /api/clientes/transferencias | GET | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/espera_transferencia.go listarEsperas |
| /api/clientes/{id} | GET | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go obtenerCliente |
| /api/clientes/{id} | PUT | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go actualizarCliente |
| /api/clientes/{id}/aptitud-cobro-cc | GET | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go aptitudCobroCC |
| /api/clientes/{id}/baja | POST | solo Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go darDeBajaCliente |
| /api/clientes/{id}/cobro-integrado | GET | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/cobro_integrado.go verCobroIntegrado |
| /api/clientes/{id}/cobro-integrado | POST | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/cobro_integrado.go iniciarCobroIntegrado |
| /api/clientes/{id}/cobro-integrado/{iid}/anotar | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/cobro_integrado.go resolverPagoTardio |
| /api/clientes/{id}/cobro-integrado/{iid}/cancelar | POST | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/cobro_integrado.go accionCobroIntegrado |
| /api/clientes/{id}/cobro-integrado/{iid}/devuelto | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/cobro_integrado.go resolverPagoTardio |
| /api/clientes/{id}/cobro-integrado/{iid}/manual | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/cobro_integrado.go accionCobroIntegrado |
| /api/clientes/{id}/cobro-integrado/{iid}/unir | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/cobro_integrado.go unirPagoTardio |
| /api/clientes/{id}/cobro-integrado/{iid}/verificar | POST | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/cobro_integrado.go accionCobroIntegrado |
| /api/clientes/{id}/cobro-integrado/{iid}/visto | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/cobro_integrado.go entenderCobroIntegrado |
| /api/clientes/{id}/cobro-previa | GET | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go previaCobroCC |
| /api/clientes/{id}/deuda-inicial | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/deuda_inicial.go corregirDeudaInicial |
| /api/clientes/{id}/movimientos | GET | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go movimientosCliente |
| /api/clientes/{id}/pagos | POST | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go cobrarCC |
| /api/clientes/{id}/pagos/{pago_id} | GET | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go detallePagoCC |
| /api/clientes/{id}/pagos/{pago_id}/anular | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/anulacion_cobro.go anularCobroCC |
| /api/clientes/{id}/pagos/{pago_id}/imprimir | POST | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go imprimirPagoCC |
| /api/clientes/{id}/reactivar | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/clientes.go reactivarCliente |
| /api/clientes/{id}/transferencia | GET | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/espera_transferencia.go verEspera |
| /api/clientes/{id}/transferencia | POST | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/espera_transferencia.go iniciarEspera |
| /api/clientes/{id}/transferencia/{eid}/cancelar | POST | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/espera_transferencia.go cancelarEspera |
| /api/clientes/{id}/transferencia/{eid}/confirmar | POST | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/espera_transferencia.go confirmarEspera |
| /api/clientes/{id}/transferencia/{eid}/revisar | POST | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/espera_transferencia.go revisarEspera |
| /api/cobros-recibidos | GET | Cajero y Dueño | con operador | pagos | backend/internal/pagos/adaptadores/http/cobros_recibidos.go listarCobrosRecibidos |
| /api/cobros-recibidos/actualizar | POST | Cajero y Dueño | con operador | pagos | backend/internal/pagos/adaptadores/http/cobros_recibidos.go actualizarCobrosRecibidos |
| /api/cobros-recibidos/cierre-z | GET | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/cobros_recibidos.go vistaPreviaCierre |
| /api/cobros-recibidos/{id}/dudas | GET | solo Dueño | - | pagos | backend/internal/pagos/adaptadores/http/cobros_recibidos.go dudasCobro |
| /api/cobros-recibidos/{id}/facturar | POST | solo Dueño | - | pagos | backend/internal/pagos/adaptadores/http/cobros_recibidos.go facturarCobro |
| /api/cobros-recibidos/{id}/no-es-venta | POST | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/cobros_recibidos.go noEsVentaCobro |
| /api/cobros-recibidos/{id}/volver-a-revisar | POST | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/cobros_recibidos.go volverARevisarCobro |
| /api/codigos/{codigo} | DELETE | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/codigos.go quitarCodigo |
| /api/codigos/{codigo} | PUT | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/codigos.go modificarCodigo |
| /api/compras | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/compras.go listarCompras |
| /api/compras | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/compras.go registrarCompra |
| /api/compras/boleta/confirmar | POST | solo Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/boleta.go confirmarBoleta |
| /api/compras/boleta/estado | GET | solo Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/boleta.go estadoBoletas |
| /api/compras/boleta/lecturas/{id} | GET | solo Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/boleta.go lecturaBoleta |
| /api/compras/boleta/leer | POST | solo Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/boleta.go leerBoleta |
| /api/compras/listas | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/listas.go listasCargadas |
| /api/compras/listas/comparar | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/listas.go compararListas |
| /api/compras/listas/confirmar | POST | solo Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/lista.go confirmarLista |
| /api/compras/listas/leer | POST | solo Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/lista.go leerLista |
| /api/compras/revisar-costos | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/compras.go revisarCostos |
| /api/compras/{id} | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/compras.go verCompra |
| /api/compras/{id}/anular | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/compras.go anularCompra |
| /api/compras/{id}/aplicar-precios | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/compras.go aplicarPrecios |
| /api/compras/{id}/pedido | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/compras.go cambiarPedidoCompra |
| /api/configuracion | GET | Cajero y Dueño | - | shared | backend/internal/shared/configuracion/http.go leer |
| /api/configuracion/atajos/restaurar | POST | Cajero y Dueño | - | shared | backend/internal/shared/configuracion/http.go restaurarAtajos |
| /api/configuracion/fiado/limite | GET | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/limite_defecto.go verLimiteDefecto |
| /api/configuracion/fiado/limite | PUT | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/limite_defecto.go fijarLimiteDefecto |
| /api/configuracion/genericos | GET | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/genericos.go RutasGenericos (en el registro) |
| /api/configuracion/genericos | POST | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/genericos.go RutasGenericos (en el registro) |
| /api/configuracion/genericos/{codigo} | PUT | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/genericos.go RutasGenericos (en el registro) |
| /api/configuracion/genericos/{codigo}/baja | POST | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/genericos.go RutasGenericos (en el registro) |
| /api/configuracion/pin-dueno | POST | Cajero y Dueño | - | shared | backend/internal/shared/configuracion/http.go cambiarPIN |
| /api/configuracion/{seccion} | PUT | Cajero y Dueño | - | shared | backend/internal/shared/configuracion/http.go guardar |
| /api/cuentas-cobro | GET | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/rutas.go listarCuentas |
| /api/cuentas-cobro | POST | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/rutas.go crearCuenta |
| /api/cuentas-cobro/{id} | PUT | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/rutas.go modificarCuenta |
| /api/cuentas-cobro/{id}/baja | POST | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/rutas.go bajaCuenta |
| /api/cuentas-cobro/{id}/cobros | PUT | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/cobros_recibidos.go configurarCobrosCuenta |
| /api/cuentas-cobro/{id}/comisiones | GET | solo Dueño | - | pagos | backend/internal/pagos/adaptadores/http/comisiones.go listarComisiones |
| /api/cuentas-cobro/{id}/comisiones | POST | solo Dueño | - | pagos | backend/internal/pagos/adaptadores/http/comisiones.go cargarComision |
| /api/cuentas-cobro/{id}/facturacion | PUT | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/cobros_recibidos.go configurarFacturacionCuenta |
| /api/cuentas-cobro/{id}/mp | POST | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/mercadopago.go conectarMP |
| /api/cuentas-cobro/{id}/mp/caja | PUT | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/mercadopago.go elegirCajaMP |
| /api/cuentas-cobro/{id}/mp/cajas | GET | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/mercadopago.go cajasMP |
| /api/cuentas-cobro/{id}/mp/quitar | POST | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/mercadopago.go quitarMP |
| /api/cuentas-cobro/{id}/mp/sucursales | GET | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/mercadopago.go sucursalesMP |
| /api/cuentas-cobro/{id}/mp/terminal | PUT | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/mercadopago.go guardarTerminalMP |
| /api/cuentas-cobro/{id}/mp/terminales | GET | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/mercadopago.go terminalesMP |
| /api/cuentas-cobro/{id}/mp/verificar | POST | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/mercadopago.go verificarMP |
| /api/cuentas-cobro/{id}/reactivar | POST | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/rutas.go reactivarCuenta |
| /api/cuits | GET | solo Dueño | - | pagos | backend/internal/pagos/adaptadores/http/rutas.go listarCuits |
| /api/cuits | POST | solo Dueño | - | pagos | backend/internal/pagos/adaptadores/http/rutas.go crearCuit |
| /api/cuits/{cuit} | PUT | solo Dueño | - | pagos | backend/internal/pagos/adaptadores/http/rutas.go modificarCuit |
| /api/cuits/{cuit}/baja | POST | solo Dueño | - | pagos | backend/internal/pagos/adaptadores/http/rutas.go bajaCuit |
| /api/cuits/{cuit}/reactivar | POST | solo Dueño | - | pagos | backend/internal/pagos/adaptadores/http/rutas.go reactivarCuit |
| /api/diagnostico | GET | solo Dueño | - | cmd | backend/cmd/server/diagnosticopantalla.go ver |
| /api/diagnostico/imprimir | POST | solo Dueño | - | cmd | backend/cmd/server/diagnosticopantalla.go imprimir |
| /api/dispositivos | GET | solo Dueño | - | shared | backend/internal/shared/sesion/dispositivos_http.go listar |
| /api/dispositivos/codigo | POST | solo Dueño | - | shared | backend/internal/shared/sesion/dispositivos_http.go codigo |
| /api/dispositivos/codigo/anular | POST | solo Dueño | - | shared | backend/internal/shared/sesion/dispositivos_http.go anular |
| /api/dispositivos/{id}/baja | POST | solo Dueño | - | shared | backend/internal/shared/sesion/dispositivos_http.go baja |
| /api/dueno/pin | POST | sin sesión | - | shared | backend/internal/shared/sesion/http.go crearPINDueno |
| /api/etiquetas | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/etiquetas.go listarEtiquetas |
| /api/etiquetas | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/etiquetas.go encolarEtiqueta |
| /api/etiquetas/datos | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go datosEtiquetas |
| /api/etiquetas/imprimir | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/etiquetas.go imprimirEtiquetas |
| /api/etiquetas/imprimir-modelo | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go imprimirConModelo |
| /api/etiquetas/modelos | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go listarModelos |
| /api/etiquetas/modelos | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go subirModelo |
| /api/etiquetas/modelos/prueba | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go pruebaSVG |
| /api/etiquetas/modelos/validar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go validarModelo |
| /api/etiquetas/modelos/{id} | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go verModelo |
| /api/etiquetas/modelos/{id}/baja | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go bajaModelo |
| /api/etiquetas/modelos/{id}/predeterminado | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go predeterminarModelo |
| /api/etiquetas/modelos/{id}/prueba | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go pruebaModelo |
| /api/etiquetas/modelos/{id}/restaurar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go restaurarModelo |
| /api/etiquetas/{id}/descartar | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/etiquetas.go descartarEtiqueta |
| /api/faltantes | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/faltantes.go listarFaltantes |
| /api/fiscal/cobros-recibidos/{id}/nota-credito | POST | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/nota_credito_cobro.go notaCreditoCobro |
| /api/fiscal/comprobantes | GET | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/comprobantes.go listarComprobantes |
| /api/fiscal/comprobantes/{id}/descartar | POST | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/contingencia.go descartar |
| /api/fiscal/comprobantes/{id}/destrabar | POST | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/contingencia.go destrabar |
| /api/fiscal/comprobantes/{id}/entrega | PUT | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/comprobantes.go registrarEntrega |
| /api/fiscal/comprobantes/{id}/nota-credito | POST | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/nota_credito_venta.go notaCreditoCuenta |
| /api/fiscal/comprobantes/{id}/receptor | POST | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/contingencia.go receptor |
| /api/fiscal/comprobantes/{id}/reenviar | POST | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/contingencia.go reenviar |
| /api/fiscal/conciliacion | GET | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/conciliacion.go conciliacion |
| /api/fiscal/condiciones-iva | GET | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/rutas.go condicionesIVA |
| /api/fiscal/cuits | GET | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/rutas.go listar |
| /api/fiscal/cuits/{cuit} | PUT | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/rutas.go guardarDatos |
| /api/fiscal/cuits/{cuit}/certificado | POST | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/rutas.go cargarCertificado |
| /api/fiscal/cuits/{cuit}/facturado-externo | GET | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/facturado_externo.go listarFacturadoExterno |
| /api/fiscal/cuits/{cuit}/facturado-externo/nada | POST | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/facturado_externo.go sinFacturadoExterno |
| /api/fiscal/cuits/{cuit}/facturado-externo/{mes} | PUT | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/facturado_externo.go guardarFacturadoExterno |
| /api/fiscal/cuits/{cuit}/facturado-externo/{mes}/borrar | POST | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/facturado_externo.go borrarFacturadoExterno |
| /api/fiscal/cuits/{cuit}/rubros | GET | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/rutas.go leerRubros |
| /api/fiscal/cuits/{cuit}/rubros | PUT | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/rutas.go guardarRubros |
| /api/fiscal/cuits/{cuit}/wsaa/probar | POST | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/rutas.go probar |
| /api/fiscal/exportacion/comprobantes | GET | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/conciliacion.go exportarComprobantes |
| /api/fiscal/exportacion/paquete | GET | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/conciliacion.go exportarPaquete |
| /api/fiscal/pendientes | GET | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/contingencia.go pendientes |
| /api/fiscal/pendientes/{id}/reintentar | POST | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/contingencia.go reintentar |
| /api/fiscal/tope | GET | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/tope.go resumenTope |
| /api/fiscal/topes | GET | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/tope.go listarTopes |
| /api/fiscal/topes | POST | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/tope.go altaTope |
| /api/fiscal/topes/{id} | PUT | solo Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/tope.go editarTope |
| /api/fotos-internet | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/fotos_internet.go responderBusquedaFotos |
| /api/fotos-internet/buscar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/fotos_internet.go empezarBusquedaFotos |
| /api/fotos-internet/detener | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/fotos_internet.go detenerBusquedaFotos |
| /api/fotos-internet/por-revisar | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/fotos_internet.go fotosPorRevisar |
| /api/grupos-precio | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/grupos_precio.go listarGruposPrecio |
| /api/grupos-precio | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/grupos_precio.go crearGrupoPrecio |
| /api/grupos-precio/costo-nuevo | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/pendientes_productos.go gruposConCostoNuevo |
| /api/grupos-precio/juntar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/pendientes_productos.go juntarEnGrupo |
| /api/grupos-precio/sugeridos | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/pendientes_productos.go gruposSugeridos |
| /api/grupos-precio/{id} | DELETE | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/grupos_precio.go borrarGrupoPrecio |
| /api/grupos-precio/{id} | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/grupos_precio.go verGrupoPrecio |
| /api/grupos-precio/{id} | PUT | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/grupos_precio.go modificarGrupoPrecio |
| /api/grupos-precio/{id}/productos | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/grupos_precio.go sumarAGrupoPrecio |
| /api/grupos-precio/{id}/productos/{producto_id} | DELETE | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/grupos_precio.go sacarDeGrupoPrecio |
| /api/ia/categorizacion/sugerir | POST | solo Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/categorizacion.go sugerir |
| /api/ia/categorizacion/sugerir-filas | POST | solo Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/categorizacion.go sugerirFilas |
| /api/ia/clave | PUT | Cajero y Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/rutas.go guardarClave |
| /api/ia/clave/borrar | POST | Cajero y Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/rutas.go borrarClave |
| /api/ia/estado | GET | Cajero y Dueño | solo Dueño | compras_ia | backend/internal/compras_ia/adaptadores/http/rutas.go estado |
| /api/ia/modelos | GET | Cajero y Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/modelos.go modelos |
| /api/ia/modelos | PUT | Cajero y Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/modelos.go cambiarModelos |
| /api/ia/modelos/disponibles | GET | solo Dueño | - | compras_ia | backend/internal/compras_ia/adaptadores/http/modelos.go modelosDisponibles |
| /api/impresora/avisos | GET | Cajero y Dueño | - | hardware | backend/internal/hardware/adaptadores/http/rutas.go avisos |
| /api/impresora/cajon | POST | solo Dueño | - | hardware | backend/internal/hardware/adaptadores/http/rutas.go cajon |
| /api/impresora/estado | GET | solo Dueño | - | hardware | backend/internal/hardware/adaptadores/http/rutas.go estado |
| /api/impresora/prueba | POST | solo Dueño | - | hardware | backend/internal/hardware/adaptadores/http/rutas.go prueba |
| /api/informes/control | GET | solo Dueño | - | pos | backend/internal/pos/adaptadores/http/informe_control.go informeControl |
| /api/informes/control.csv | GET | solo Dueño | - | pos | backend/internal/pos/adaptadores/http/informe_control.go informeControlCSV |
| /api/informes/control/imprimir | POST | solo Dueño | - | pos | backend/internal/pos/adaptadores/http/planillas.go imprimirPeriodo |
| /api/informes/mapa-productos | GET | solo Dueño | - | pos | backend/internal/pos/adaptadores/http/rentabilidad.go mapaProductos |
| /api/informes/rentabilidad | GET | solo Dueño | solo Dueño | pos | backend/internal/pos/adaptadores/http/rentabilidad.go rentabilidad |
| /api/informes/rentabilidad.csv | GET | solo Dueño | - | pos | backend/internal/pos/adaptadores/http/planillas.go rentabilidadCSV |
| /api/informes/rentabilidad/imprimir | POST | solo Dueño | - | pos | backend/internal/pos/adaptadores/http/planillas.go imprimirPeriodo |
| /api/informes/ventas | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/informe.go informeVentas |
| /api/informes/ventas.csv | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/informe.go informeVentasCSV |
| /api/informes/ventas/hora-pico | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/informe.go horaPicoVentas |
| /api/informes/ventas/imprimir | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/informe.go imprimirInformeVentas |
| /api/lotes-tarjeta | GET | solo Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/control_lote.go lotesTarjeta |
| /api/lotes-tarjeta/controlar | POST | solo Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/control_lote.go controlarLote |
| /api/mermas | GET | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/mermas.go listarMermas |
| /api/mermas | POST | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/mermas.go registrarMerma |
| /api/mermas.csv | GET | solo Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/mermas_planilla.go mermasCSV |
| /api/mermas/imprimir | POST | solo Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/mermas_planilla.go imprimirMermas |
| /api/mermas/vista-previa | GET | Cajero y Dueño | - | contabilidad | backend/internal/contabilidad/adaptadores/http/mermas.go vistaPreviaMerma |
| /api/notas-turno | GET | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/notas_turno.go listarNotas |
| /api/notas-turno | POST | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/notas_turno.go crearNota |
| /api/notas-turno/{id}/hecha | POST | Cajero y Dueño | con operador | contabilidad | backend/internal/contabilidad/adaptadores/http/notas_turno.go marcarNotaHecha |
| /api/ofertas | GET | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/rutas.go listar |
| /api/ofertas | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/rutas.go crear |
| /api/ofertas/alertas | GET | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/rutas.go alertas |
| /api/ofertas/carteles | GET | solo Dueño | Dueño o Encargado | ofertas | backend/internal/ofertas/adaptadores/http/carteles.go cartelesLote |
| /api/ofertas/carteles/colgados | GET | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/cartel_colgado.go cartelesColgados |
| /api/ofertas/carteles/sacados | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/cartel_colgado.go cartelesSacados |
| /api/ofertas/publicacion | POST | solo Dueño | solo Dueño | ofertas | backend/internal/ofertas/adaptadores/http/pieza.go publicacionVarias |
| /api/ofertas/publicacion/disenos | GET | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/pieza.go listarDisenos |
| /api/ofertas/publicacion/disenos | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/pieza.go crearDiseno |
| /api/ofertas/publicacion/disenos/{id}/baja | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/pieza.go bajaDiseno |
| /api/ofertas/publicacion/texto-ia | POST | solo Dueño | solo Dueño | compras_ia | backend/internal/compras_ia/adaptadores/http/asistente.go textoOfertas |
| /api/ofertas/salidas | GET | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/participantes.go salidas |
| /api/ofertas/simular | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/rutas.go simular |
| /api/ofertas/sugerencias | GET | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/combos.go sugerencias |
| /api/ofertas/sugerencias/aceptar | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/combos.go aceptarSugerencia |
| /api/ofertas/{id} | GET | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/rutas.go ver |
| /api/ofertas/{id} | PUT | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/rutas.go modificar |
| /api/ofertas/{id}/activar | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/rutas.go activar |
| /api/ofertas/{id}/cartel | GET | solo Dueño | solo Dueño | ofertas | backend/internal/ofertas/adaptadores/http/carteles.go partesCartel |
| /api/ofertas/{id}/finalizar | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/rutas.go finalizar |
| /api/ofertas/{id}/participantes/{producto_id}/aceptar | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/participantes.go aceptarParticipante |
| /api/ofertas/{id}/publicacion | GET | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/publicacion.go publicacion |
| /api/ofertas/{id}/publicada | POST | solo Dueño | solo Dueño | ofertas | backend/internal/ofertas/adaptadores/http/publicacion.go publicada |
| /api/ofertas/{id}/resultado | GET | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/combos.go resultado |
| /api/ofertas/{id}/salidas/vistas | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/participantes.go salidasVistas |
| /api/operador | GET | Cajero y Dueño | - | shared | backend/internal/shared/usuarios/http.go verOperador |
| /api/operador | POST | Cajero y Dueño | - | shared | backend/internal/shared/usuarios/http.go cambiarOperador |
| /api/operador/salir | POST | Cajero y Dueño | - | shared | backend/internal/shared/usuarios/http.go salir |
| /api/pagos-pendientes | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/agenda.go listarPagosPendientes |
| /api/pagos-pendientes | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/agenda.go altaPagoPendiente |
| /api/pagos-pendientes/avisos | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/agenda.go avisosPagosPendientes |
| /api/pagos-pendientes/{id} | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/agenda.go verPagoPendiente |
| /api/pagos-pendientes/{id}/anular | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/agenda.go anularPagoPendiente |
| /api/pagos-pendientes/{id}/pagado | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/agenda.go pagoPagado |
| /api/pagos-pendientes/{id}/reabrir | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/agenda.go reabrirPagoPendiente |
| /api/pedidos | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/reposicion.go listarPedidos |
| /api/pedidos | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/reposicion.go crearPedido |
| /api/pedidos/encargo/opciones | GET | solo Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/encargo.go opcionesEncargo |
| /api/pedidos/{id} | GET | solo Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/reposicion.go verPedido |
| /api/pedidos/{id} | PUT | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/reposicion.go modificarPedido |
| /api/pedidos/{id}/anular | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/agenda.go anularPedido |
| /api/pedidos/{id}/comparacion | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/agenda.go compararPedido |
| /api/pedidos/{id}/descartar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/reposicion.go descartarPedido |
| /api/pedidos/{id}/encargar | POST | solo Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/encargo.go encargarPedido |
| /api/pedidos/{id}/encargo | GET | solo Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/encargo.go verEncargo |
| /api/pedidos/{id}/encargo/fotos/{foto} | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/encargo.go fotoEncargo |
| /api/pedidos/{id}/enviar | POST | solo Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/reposicion.go enviarPedido |
| /api/pedidos/{id}/recepcion | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/recepcion.go verRecepcion |
| /api/pedidos/{id}/recepcion/fotos/{foto} | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/recepcion.go fotoRemito |
| /api/pedidos/{id}/recibido | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/agenda.go pedidoRecibido |
| /api/primer-uso | GET | Cajero y Dueño | - | shared | backend/internal/shared/configuracion/primeruso.go verPrimerUso |
| /api/primer-uso/terminado | POST | Cajero y Dueño | - | shared | backend/internal/shared/configuracion/primeruso.go terminarPrimerUso |
| /api/productos | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/productos.go listarProductos |
| /api/productos | POST | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/productos.go crearProducto |
| /api/productos/desactualizados | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/desactualizados.go preciosDesactualizados |
| /api/productos/importar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/importador.go subirListaProductos |
| /api/productos/marcas | GET | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/ficha.go marcas |
| /api/productos/para-revisar | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/pendientes_productos.go paraRevisar |
| /api/productos/total | GET | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/productos.go totalProductos |
| /api/productos/{id} | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/productos.go verProducto |
| /api/productos/{id} | PUT | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/productos.go modificarProducto |
| /api/productos/{id}/baja | POST | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/productos.go bajaProducto |
| /api/productos/{id}/codigos | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/productos.go codigosProducto |
| /api/productos/{id}/codigos | POST | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/codigos.go agregarCodigo |
| /api/productos/{id}/etiqueta | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go datosEtiquetaProducto |
| /api/productos/{id}/faltante | DELETE | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/faltantes.go quitarFaltante |
| /api/productos/{id}/faltante | POST | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/faltantes.go anotarFaltante |
| /api/productos/{id}/foto | DELETE | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/fotos.go quitarFoto |
| /api/productos/{id}/foto | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/fotos.go verFoto |
| /api/productos/{id}/foto | POST | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/fotos.go subirFoto |
| /api/productos/{id}/foto/quitar-fondo | POST | solo Dueño | solo Dueño | compras_ia | backend/internal/compras_ia/adaptadores/http/fondo.go quitarFondo |
| /api/productos/{id}/foto/sugerida | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/ean.go usarFotoSugerida |
| /api/productos/{id}/foto/sugerida/buscar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/ean.go buscarFotoSugerida |
| /api/productos/{id}/foto/sugerida/descartar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/fotos_internet.go descartarFotosSugeridas |
| /api/productos/{id}/foto/volver | POST | solo Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/fotos.go volverFoto |
| /api/productos/{id}/historial | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/productos.go historial |
| /api/productos/{id}/historial-precios | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/ficha.go historialPrecios |
| /api/productos/{id}/reactivar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/productos.go reactivarProducto |
| /api/productos/{id}/resumen-ventas | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/pendientes_productos.go resumenVentas |
| /api/productos/{id}/stock-minimo | PUT | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/pendientes_productos.go stockMinimo |
| /api/productos/{id}/stock/ajuste | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/stock.go ajustarStock |
| /api/productos/{id}/stock/inicial | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/pendientes_productos.go stockInicial |
| /api/productos/{id}/stock/movimientos | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/stock_movimientos.go movimientosStock |
| /api/productos/{id}/vencimiento | PUT | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/desactualizados.go vencimiento |
| /api/productos/{id}/ventas-resumen | GET | Cajero y Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/ficha.go resumenFicha |
| /api/proveedores | GET | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/proveedores.go listarProveedores |
| /api/proveedores | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/proveedores.go crearProveedor |
| /api/proveedores/{id} | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/proveedores.go verProveedor |
| /api/proveedores/{id} | PUT | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/proveedores.go modificarProveedor |
| /api/proveedores/{id}/baja | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/proveedores.go bajaProveedor |
| /api/proveedores/{id}/impuestos | PUT | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/impuestos.go guardarImpuestosProveedor |
| /api/proveedores/{id}/pedido-minimo | PUT | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/proveedores.go guardarPedidoMinimo |
| /api/proveedores/{id}/productos | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/proveedores.go productosDelProveedor |
| /api/proveedores/{id}/reactivar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/proveedores.go reactivarProveedor |
| /api/reposicion | GET | solo Dueño | solo Dueño | catalogo | backend/internal/catalogo/adaptadores/http/reposicion.go verReposicion |
| /api/reposicion/asignar-proveedor | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/compras.go asignarProveedor |
| /api/rubros | GET | Cajero y Dueño | con operador | catalogo | backend/internal/catalogo/adaptadores/http/rubros.go listarRubros |
| /api/rubros | POST | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/rubros.go crearRubro |
| /api/rubros/resumen | GET | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/pendientes_productos.go resumenRubros |
| /api/rubros/{id} | DELETE | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/pendientes_productos.go borrarRubro |
| /api/rubros/{id} | GET | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/rubros.go verRubro |
| /api/rubros/{id} | PUT | Cajero y Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/rubros.go modificarRubro |
| /api/rubros/{id}/ajustes | PUT | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/pendientes_productos.go ajustesRubro |
| /api/rubros/{id}/baja | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/rubros.go bajaRubro |
| /api/rubros/{id}/reactivar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/rubros.go reactivarRubro |
| /api/salud/avisos | GET | Cajero y Dueño | solo Dueño | contabilidad | backend/internal/contabilidad/adaptadores/http/salud.go avisosSalud |
| /api/sesion | GET | sin sesión | - | shared | backend/internal/shared/sesion/http.go estado |
| /api/sesion/emparejar | POST | sin sesión | - | shared | backend/internal/shared/sesion/http.go emparejar |
| /api/sinonimos | GET | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/sinonimos.go listarSinonimos |
| /api/sinonimos | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/sinonimos.go crearSinonimo |
| /api/sinonimos/{id} | DELETE | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/sinonimos.go quitarSinonimo |
| /api/sinonimos/{id}/activar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/sinonimos.go fijarSinonimo |
| /api/sinonimos/{id}/desactivar | POST | solo Dueño | - | catalogo | backend/internal/catalogo/adaptadores/http/sinonimos.go fijarSinonimo |
| /api/sorteos | GET | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go listarSorteos |
| /api/sorteos | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go crearSorteo |
| /api/sorteos/cupones/{id}/reimprimir | POST | Cajero y Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go reimprimir |
| /api/sorteos/en-marcha | GET | Cajero y Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go enMarcha |
| /api/sorteos/simular | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go simularSorteo |
| /api/sorteos/{id} | GET | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go verSorteo |
| /api/sorteos/{id} | PUT | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go modificarSorteo |
| /api/sorteos/{id}/cupones | GET | Cajero y Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go cupones |
| /api/sorteos/{id}/cupones-gratis | POST | Cajero y Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go cuponGratis |
| /api/sorteos/{id}/ganador | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go ganador |
| /api/sorteos/{id}/reanudar | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go reanudar |
| /api/sorteos/{id}/retiro | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go retiro |
| /api/sorteos/{id}/suspender | POST | solo Dueño | - | ofertas | backend/internal/ofertas/adaptadores/http/sorteos.go suspender |
| /api/transferencias-a-elegir | GET | Cajero y Dueño | - | pagos | backend/internal/pagos/adaptadores/http/transferencia_a_elegir.go transferenciasAElegir |
| /api/transferencias-a-elegir/{pago} | POST | solo Dueño | - | pagos | backend/internal/pagos/adaptadores/http/transferencia_a_elegir.go elegirTransferencia |
| /api/usuarios | GET | Cajero y Dueño | - | shared | backend/internal/shared/usuarios/http.go listar |
| /api/usuarios | POST | Cajero y Dueño | - | shared | backend/internal/shared/usuarios/http.go crear |
| /api/usuarios/{id}/baja | POST | Cajero y Dueño | - | shared | backend/internal/shared/usuarios/http.go baja |
| /api/usuarios/{id}/desbloquear | POST | Cajero y Dueño | - | shared | backend/internal/shared/usuarios/http.go desbloquear |
| /api/usuarios/{id}/permisos | GET | Cajero y Dueño | - | shared | backend/internal/shared/usuarios/http.go verPermisos |
| /api/usuarios/{id}/permisos | PUT | Cajero y Dueño | - | shared | backend/internal/shared/usuarios/http.go fijarPermisos |
| /api/usuarios/{id}/pin | POST | Cajero y Dueño | - | shared | backend/internal/shared/usuarios/http.go cambiarPIN |
| /api/usuarios/{id}/reactivar | POST | Cajero y Dueño | - | shared | backend/internal/shared/usuarios/http.go reactivar |
| /api/usuarios/{id}/vista-simple | PUT | solo Dueño | - | shared | backend/internal/shared/usuarios/http.go fijarVistaSimple |
| /api/ventas | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/devoluciones.go listarVentas |
| /api/ventas/{id} | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/devoluciones.go detalleVenta |
| /api/ventas/{id}/comprobantes/{cid}/imprimir | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/reimpresion.go reimprimirComprobante |
| /api/ventas/{id}/comprobantes/{cid}/nota-credito | POST | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/nota_credito_venta.go notaCreditoVenta |
| /api/ventas/{id}/descartar | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/espera.go descartarEspera |
| /api/ventas/{id}/devoluciones | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/devoluciones.go registrarDevolucion |
| /api/ventas/{id}/devoluciones/previa | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/devoluciones.go previaDevolucion |
| /api/ventas/{id}/factura-de-nuevo | GET | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/nota_credito_venta.go opcionesFacturaDeNuevo |
| /api/ventas/{id}/factura-de-nuevo | POST | Cajero y Dueño | - | fiscal | backend/internal/fiscal/adaptadores/http/nota_credito_venta.go facturaDeNuevo |
| /api/ventas/{id}/items/{item_id}/restaurar | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/ticket.go restaurarItem |
| /api/ventas/{id}/nota | PUT | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/nota.go fijarNota |
| /api/ventas/{id}/recuperar | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/espera.go recuperarDescartado |
| /api/ventas/{id}/reimprimir | POST | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/reimpresion.go reimprimirVenta |
| /api/ventas/{id}/sena | PUT | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/sena.go fijarSena |
| /api/visor/ticket | GET | Cajero y Dueño | - | pos | backend/internal/pos/adaptadores/http/visor.go visorTicket |
| /assets/ | GET | sin sesión | sin vincular | shared | backend/internal/shared/web/web.go asset |
| /celular/{archivo} | GET | sin sesión | sin vincular | shared | backend/internal/shared/web/celular.go delCelular |
| /salud | GET | sin sesión | - | shared | backend/internal/shared/servidor/servidor.go NuevoMux (en el registro) |
| /sw.js | GET | sin sesión | sin vincular | shared | backend/internal/shared/web/celular.go RutasCelular (en el registro) |
| /ws | GET | Cajero y Dueño | vinculado | shared | backend/internal/shared/tiemporeal/ws.go ws |
| /{$} | GET | sin sesión | sin vincular | shared | backend/internal/shared/web/web.go index |
