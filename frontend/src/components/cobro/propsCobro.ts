// Props del modal de cobro (T-DIS-01 Tanda 3): el tipo vive acá para que el script del componente quede corto.
import type { AptitudCobro, CuentaCobro, MedioPago, PagoParcialCobro } from '../../lib/cobro'
import type { ImpresionDefault, ImpresionModo } from '../../lib/clientesApi'
import type { PedidoPoint, PedidoQR } from '../../lib/cobroQR'
import type { PasoCobro } from '../../lib/listaMedios'
import type { ClienteVentaEnTicket, CuitFacturable, PedidoCobrar } from '../../lib/ticket'

export type { PasoCobro }

export interface PropsModalCobro {
  totalFinalCentavos: number
  /** Tramos ya aprobados de esta venta: el modal cobra solo el restante (RF-06). */
  pagosParciales?: PagoParcialCobro[]
  cliente?: ClienteVentaEnTicket | null
  fiadoEnabled?: boolean
  /** Con los lotes apagados, la tarjeta a mano no pide lote ni cupón (propuesta 0140). */
  controlarLotes?: boolean
  cuentas?: CuentaCobro[]
  /** Ticket marcado como Factura (tecla C, T-PC3-04) y CUIT listos para facturar. */
  facturar?: boolean
  cuitsFacturables?: CuitFacturable[]
  impresionModo?: ImpresionModo
  impresionDefault?: ImpresionDefault
  enviando?: boolean
  errorExterno?: string | null
  /** Código del error del backend (falta_receptor, rubro_no_habilitado_c…): el modal reacciona al código, no al texto. */
  codigoErrorExterno?: string | null
  teclas?: {
    billete1000: string
    billete2000: string
    billete10000: string
    billete20000: string
    justo: string
    confirmarImprimir: string
    /** Tecla de asignar cliente (W): la nombra el aviso de fiado sin cliente. */
    asignarCliente?: string
    /** Tecla de «Con factura» (C): la nombra la línea «Sin factura · C» bajo el total. */
    facturarC?: string
    /** Tecla de cada medio de pago. */
    medios?: Record<MedioPago, string>
  }
  /** Flag mp_integracion_enabled (T-PC2-03). */
  qrIntegrado?: boolean
  /** Flag mp_integracion_enabled + mp_point en terminales (T-PC2-06). */
  pointIntegrado?: boolean
  /** Viene de «Pasar a Manual»: QR a mano en esa cuenta, con el aviso (RF-77). */
  manualQR?: { cuentaCobroId: number; aviso: string } | null
  /** Pide la orden QR; devuelve el mensaje de error o null. */
  onPedirQR?: (p: PedidoQR) => Promise<string | null>
  /** Viene de «Pasar a Manual» en una transferencia: Manual en esa cuenta, con el aviso (RN-03). */
  manualTransferencia?: { cuentaCobroId: number; aviso: string; conCandidatas?: boolean } | null
  /** Abre la espera de la transferencia; devuelve el mensaje de error o null. */
  onPedirTransferencia?: (p: PedidoQR) => Promise<string | null>
  /** Viene de «Pasar a Manual» en Point: tarjeta manual en esa cuenta, con el aviso (RN-14). */
  manualPoint?: { cuentaCobroId: number; aviso: string } | null
  /** Inicia el cobro en terminal Point; devuelve el mensaje de error o null. */
  onPedirPoint?: (p: PedidoPoint) => Promise<string | null>
  /** Dejar de esperar la respuesta del cobro, sin cortar el pedido (F-006). null: no hay un cobro que soltar. */
  onSoltar?: (() => void) | null
  onPasoChange?: (paso: PasoCobro) => void
  onCampoTextoChange?: (enTexto: boolean) => void
  onConfirmarCobro: (pedido: PedidoCobrar) => Promise<boolean>
  onCancelar: () => void
  /** Se devolvieron las partes ya cobradas: la caja relee los avisos de esos cobros. */
  onPartesDevueltas?: () => void
  /** Se devolvió todo lo cobrado y se volvió al ticket: la caja lo dice. */
  onDevuelto?: (centavos: number) => void
  onLimpiarError?: () => void
  /** Pide la aptitud de las cuentas y el tope al abrir (T-PC3-05); null si no se pudo (offline). */
  cargarAptitud?: () => Promise<AptitudCobro | null>
  /** Artículos del ticket, para la franja «A cobrar». */
  articulos?: number | null
  /** «Pedir factura» (lo mismo que la tecla C de la caja). */
  onFacturar?: () => void
  /** Medio con el que abrir (desde una espera terminada sin pago); null = Efectivo. */
  medioInicial?: MedioPago | null
  /** Cuenta de `medioInicial` (la de la transferencia que llegó, RF-80); null = la que se propone siempre. */
  cuentaMedioInicial?: number | null
  /** RF-86: desde cuándo debe el cliente del fiado (ISO). */
  debeDesde?: string | null
}
