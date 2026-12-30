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

/** Inicio común del Encargado (lámina 04f): etiquetas y lo que espera al Dueño. Ni notas, ni avisos, ni ventas. */
export async function cargarInicioEncargado(api: Pick<ApiCelular, 'pedir'>): Promise<{ etiquetas: number; ofertas: number; pedidos: number }> {
  // Lo que no contesta no se muestra.
  const cuantos = (p: Promise<unknown[] | undefined>) => p.then((l) => l?.length ?? 0, () => 0)
  const [etiquetas, ofertas, pedidos] = await Promise.all([
    api.pedir<unknown[]>('GET', '/api/etiquetas?estado=PENDIENTE').then((l) => l.length),
    cuantos(api.pedir<{ ofertas?: unknown[] }>('GET', '/api/celular/ofertas').then((r) => r.ofertas)),
    cuantos(api.pedir<{ pedidos?: unknown[] }>('GET', '/api/celular/pedidos').then((r) => r.pedidos)),
  ])
  return { etiquetas, ofertas, pedidos }
}
