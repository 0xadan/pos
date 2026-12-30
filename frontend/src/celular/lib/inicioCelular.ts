// Inicio (CP-105, RF-91): notas pendientes y etiquetas sin imprimir. No se pide nada que traiga plata del negocio.
import type { Api } from '../../lib/api'
import { crearClienteNotasTurno, type NotaTurno } from '../../lib/notasTurnoApi'
import type { ApiCelular } from './apiCelular'

export async function cargarInicio(api: Pick<ApiCelular, 'pedir'>): Promise<{ notas: NotaTurno[]; etiquetas: number }> {
  const [notas, etiquetas] = await Promise.all([
    crearClienteNotasTurno(api as Api).listarNotas('pendientes'),
    api.pedir<unknown[]>('GET', '/api/etiquetas?estado=PENDIENTE'),
  ])
  // La más nueva arriba.
  return { notas: [...notas].sort((a, b) => b.creadaEn.localeCompare(a.creadaEn)), etiquetas: etiquetas.length }
}
