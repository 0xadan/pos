// El motor de ofertas del ticket en el celular, para vender sin sistema (RF-95). La PC es la referencia: los vectores
// de testdata/ofertas/ticket.json los genera Go.
export { aplicarOfertas, MSG_OFERTA_NETO_CERO, totalDe } from './motor'
export { quitarRenglon, restarUno, sumarProducto, sumarUno, type Datos, type Pedido, type Ticket } from './ticket'
export { ErrorTicket, type Renglon, type TipoRenglon } from './tipos'
