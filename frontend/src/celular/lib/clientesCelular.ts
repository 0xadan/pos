// Clientes y fiado en el celular (RF-21, láminas 04e).
import type { MovimientoCC } from '../../lib/clientesApi'

/** «Deben»: solo quien debe. En los dos filtros, primero quien más debe. */
export function listaClientes<C extends { nombre: string; saldoCentavos: number }>(clientes: C[], filtro: 'deben' | 'todos'): C[] {
  const l = filtro === 'deben' ? clientes.filter((c) => c.saldoCentavos > 0) : [...clientes]
  return l.sort((a, b) => b.saldoCentavos - a.saldoCentavos || a.nombre.localeCompare(b.nombre, 'es'))
}

export function nombreMovimiento(m: Pick<MovimientoCC, 'tipo' | 'medio' | 'anulacion'>): string {
  switch (m.tipo) {
    case 'CARGO':
      return 'Venta'
    case 'SALDO_INICIAL':
      return 'Deuda inicial'
    case 'AJUSTE':
      return 'Ajuste'
    case 'PAGO': {
      const como =
        m.medio === 'EFECTIVO' ? ' en efectivo' : m.medio === 'TRANSFERENCIA' ? ' por transferencia' : m.medio === 'QR' ? ' con QR' : m.medio === 'TARJETA' ? ' con tarjeta' : ''
      return `Pago${como}${m.anulacion ? ' · anulado' : ''}`
    }
  }
}
