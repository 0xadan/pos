// Inicio (CP-105, RF-91): notas pendientes y etiquetas sin imprimir. No se pide nada que traiga plata del negocio.
import type { Api } from '../../lib/api'
import { fechaEnAR } from '../../lib/fechaAR'
import { crearClienteNotasTurno, type NotaTurno } from '../../lib/notasTurnoApi'
import { crearClienteProductos, type Producto } from '../../lib/productosApi'
import type { ApiCelular } from './apiCelular'

export async function cargarNotas(api: Pick<ApiCelular, 'pedir'>): Promise<NotaTurno[]> {
  // La más nueva arriba.
  return [...(await crearClienteNotasTurno(api as Api).listarNotas('pendientes'))].sort((a, b) => b.creadaEn.localeCompare(a.creadaEn))
}

export interface PorVencer {
  id: number
  nombre: string
  venceEl: string
}

/** Lo vencido y lo que vence en 7 días, primero lo que vence antes (RF-36). */
export async function pedirPorVencer(api: Pick<ApiCelular, 'pedir'>): Promise<PorVencer[]> {
  const todos: Producto[] = []
  let desdeId: number | undefined
  do {
    const pagina = await crearClienteProductos(api as Api).listar({ revisar: 'por_vencer', desdeId })
    todos.push(...pagina)
    desdeId = pagina.length === 500 ? pagina[pagina.length - 1].id : undefined
  } while (desdeId !== undefined)
  return todos
    .flatMap((p) => (p.activo && p.venceEl !== null ? [{ id: p.id, nombre: p.nombre, venceEl: p.venceEl }] : []))
    .sort((a, b) => a.venceEl.localeCompare(b.venceEl) || a.nombre.localeCompare(b.nombre, 'es'))
}

/** Inicio del Cajero (RF-79): notas, etiquetas y cuántos vencen (undefined: no contestó, y lo demás se ve igual). */
export async function cargarInicio(api: Pick<ApiCelular, 'pedir'>, hoy: string = fechaEnAR(new Date())): Promise<{ notas: NotaTurno[]; etiquetas: number; vencen: { cantidad: number; vencidos: number } | undefined }> {
  const [notas, etiquetas, vencen] = await Promise.all([
    cargarNotas(api),
    api.pedir<unknown[]>('GET', '/api/etiquetas?estado=PENDIENTE'),
    pedirPorVencer(api).catch(() => undefined),
  ])
  return { notas, etiquetas: etiquetas.length, vencen: vencen && { cantidad: vencen.length, vencidos: vencen.filter((p) => p.venceEl < hoy).length } }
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
