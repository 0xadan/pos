// «Esperar transferencia» del cobro de cuenta (T-NUE-45, RF-08, RF-21, ADR 0102). Una clave de solicitud por cobro sin
// resolver; la búsqueda la hace el backend y acá se consulta cada 2 s mientras `buscando`. Nunca se elige sola entre
// varias candidatas. Confirmar es idempotente (por el ID del pago): ante la duda se vuelve a tocar.
import { ErrorApi } from '../lib/api'
import type { ClienteClientesApi, EsperaCC, PedidoEsperaCC, ResultadoCobroCC } from '../lib/clientesApi'
import { claveNueva, clasificarError } from '../lib/cobroCuentaPendiente'
import { mensajeErrorCC } from './flujoCobroCC.svelte'

export const INTERVALO_ESPERA_CC_MS = 2000

export type ApiEsperaCC = Pick<ClienteClientesApi, 'verEsperaCC' | 'iniciarEsperaCC' | 'confirmarEsperaCC' | 'cancelarEsperaCC' | 'revisarEsperaCC'>

export function crearEsperaCC(api: ApiEsperaCC, alAprobar: (clienteId: number, r: ResultadoCobroCC, e: EsperaCC) => Promise<void> | void) {
  let espera = $state.raw<EsperaCC | null>(null)
  let elegida = $state<number | null>(null)
  let enviando = $state(false)
  let error = $state<string | null>(null)
  /** La cuenta o la integración no permiten esperar: queda anotar a mano. */
  let sinAuto = $state(false)
  let clienteId = 0
  let clave: string | null = null
  let reloj: ReturnType<typeof setInterval> | null = null

  function detener(): void {
    if (reloj !== null) clearInterval(reloj)
    reloj = null
  }

  function poner(e: EsperaCC | null): void {
    if (e === null || e.estado !== 'EsperandoPago') {
      espera = null
      elegida = null
      detener()
      return
    }
    espera = e
    if (!e.candidatas.some((c) => c.id === elegida)) elegida = e.candidatas.length === 1 ? e.candidatas[0].id : null
    if (!e.buscando) detener()
    else if (reloj === null) reloj = setInterval(() => void consultar(), INTERVALO_ESPERA_CC_MS)
  }

  async function consultar(): Promise<void> {
    const antes = espera
    if (antes === null || enviando) return
    try {
      const e = await api.verEsperaCC(clienteId)
      if (espera?.id !== antes.id) return
      if (e !== null && e.estado !== 'EsperandoPago') error = e.estado === 'Aprobado' ? 'Ese cobro ya se registró.' : 'La espera se canceló.'
      poner(e)
    } catch {
      /* se vuelve a consultar en el próximo turno */
    }
  }

  async function con(accion: () => Promise<void>): Promise<void> {
    if (enviando) return
    enviando = true
    error = null
    try {
      await accion()
    } catch (e) {
      error = mensajeErrorCC(e)
      if (e instanceof ErrorApi && e.codigo === 'no_disponible') sinAuto = true
      if (clasificarError(e, true) !== 'incierto') clave = null
    } finally {
      enviando = false
    }
  }

  return {
    get espera() { return espera },
    get elegida() { return elegida },
    get enviando() { return enviando },
    get error() { return error },
    get sinAuto() { return sinAuto },
    elegir(id: number): void {
      elegida = id
    },
    detener,
    /** Al elegir el cliente: si quedó una espera abierta, se retoma. */
    async reanudar(id: number): Promise<void> {
      detener()
      espera = null
      error = null
      clave = null
      clienteId = id
      try {
        const e = await api.verEsperaCC(id)
        if (clienteId === id) poner(e)
      } catch {
        /* sin red: queda el formulario */
      }
    },
    async iniciar(id: number, p: Omit<PedidoEsperaCC, 'claveSolicitud'>): Promise<void> {
      await con(async () => {
        clienteId = id
        clave ??= claveNueva()
        poner(await api.iniciarEsperaCC(id, { ...p, claveSolicitud: clave }))
      })
    },
    async confirmar(): Promise<void> {
      const e = espera
      const pago = elegida
      if (e === null || pago === null) return
      await con(async () => {
        const r = await api.confirmarEsperaCC(clienteId, e.id, pago)
        clave = null
        poner(null)
        await alAprobar(clienteId, r, e)
      })
    },
    async cancelar(): Promise<void> {
      const e = espera
      if (e === null) return
      await con(async () => {
        await api.cancelarEsperaCC(clienteId, e.id)
        clave = null
        poner(null)
      })
    },
    async revisar(): Promise<void> {
      const e = espera
      if (e === null) return
      await con(async () => poner(await api.revisarEsperaCC(clienteId, e.id)))
    },
    /** «Ya pagó: cargar a mano»: se deja de mirar; el cobro a mano cancela la espera en el backend. */
    dejar(): void {
      detener()
      espera = null
      elegida = null
      clave = null
    },
  }
}

export type EsperaCCStore = ReturnType<typeof crearEsperaCC>
