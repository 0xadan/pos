// Textos de los tickets sin cobrar que coinciden con una transferencia (RF-08, RF-80, RN-23, ADR 0113). Sin datos de
// quien pagó.
import type { TicketEsperando } from './cobrosRecibidos'
import { formatearPantalla } from './dinero'

const HORA = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })

export function horaTicket(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? '—' : HORA.format(d)
}

/** Dónde está el ticket hoy (la lista lo trae; el aviso solo dice si está en espera). */
export function dondeTicket(t: Pick<TicketEsperando, 'enEspera' | 'estado'>): string {
  switch (t.estado) {
    case 'Pausada':
      return 'en espera'
    case 'EnCurso':
    case 'EsperandoPago':
      return 'abierto en la caja'
    case 'Cancelada':
      return 'descartado'
    case 'Confirmada':
      return 'ya cobrado'
    default:
      return t.enEspera ? 'en espera' : 'abierto en la caja'
  }
}

/** Los tickets del cobro que siguen sin cobrar: la lista conserva también los descartados y los ya cobrados. */
export function ticketsSinCobrar(tickets: readonly TicketEsperando[] | undefined): TicketEsperando[] {
  return (tickets ?? []).filter((t) => t.estado === undefined || t.estado === 'Pausada' || t.estado === 'EnCurso' || t.estado === 'EsperandoPago')
}

/** Renglón que confirma «Atender a otro mientras llega» (RF-08): `avisa` = la cuenta tiene «Ver cobros» prendido. */
export function textoTicketEnEspera(avisa: boolean, teclaVerEspera: string): { titulo: string; texto: string } {
  return {
    titulo: 'Ticket en espera.',
    texto: avisa ? 'Te avisamos cuando llegue la transferencia.' : `Cuando te muestre la transferencia, retomalo con ${teclaVerEspera}.`,
  }
}

/** Botón del aviso (RF-80): con otro ticket abierto, ese queda en espera. `elegir`: hay más de uno para elegir. */
export function textoRetomarYCobrar(t: Pick<TicketEsperando, 'hora' | 'totalCentavos'>, ocupaOtro: boolean, elegir: boolean): string {
  const que = ocupaOtro ? 'Dejar este en espera y cobrar' : 'Retomar y cobrar'
  return elegir ? `${que} el de las ${horaTicket(t.hora)} · ${formatearPantalla(t.totalCentavos)}` : que
}

/** «Llegaron $8.500 por transferencia.» (negrita) y «Coincide con el ticket en espera de las 11:20.» (suave). */
export function textoAvisoTicket(montoCentavos: number, tickets: readonly TicketEsperando[]): { titulo: string; texto: string } {
  const titulo = `Llegaron ${formatearPantalla(montoCentavos)} por transferencia.`
  const horas = tickets.map((t) => horaTicket(t.hora))
  const y = horas.length <= 1 ? (horas[0] ?? '—') : `${horas.slice(0, -1).join(', ')} y las ${horas[horas.length - 1]}`
  if (tickets.length === 1) return { titulo, texto: `Coincide con el ticket ${tickets[0]?.enEspera ? 'en espera' : 'abierto'} de las ${y}.` }
  return { titulo, texto: `Coincide con los tickets de las ${y}.` }
}
