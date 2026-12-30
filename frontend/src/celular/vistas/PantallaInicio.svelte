<script lang="ts">
  import { onMount } from 'svelte'
  import { ErrorApi, type Api } from '../../lib/api'
  import { crearClienteNotasTurno, type NotaTurno } from '../../lib/notasTurnoApi'
  import type { ApiCelular } from '../lib/apiCelular'
  import { textoFallo, type Avisar } from '../lib/avisos'
  import { cargarInicio, cargarInicioEncargado } from '../lib/inicioCelular'
  import Inicio from './Inicio.svelte'

  let {
    api,
    franja,
    avisar,
    encargado = false,
    soloNotas = false,
    asistente = false,
    sinPasar = undefined,
    volverAlTicket = undefined,
  }: { sinPasar?: { cantidad: number; totalCentavos: number; porError?: number }; volverAlTicket?: () => void; api: Pick<ApiCelular, 'pedir'>; franja: 'conectado' | 'sin_red'; avisar: Avisar; encargado?: boolean; asistente?: boolean; soloNotas?: boolean } = $props()

  let esperan = $state.raw<{ ofertas: number; pedidos: number } | undefined>(undefined)

  const notasApi = $derived(crearClienteNotasTurno(api as Api))
  let notas = $state.raw<NotaTurno[]>([])
  let etiquetas = $state(0)

  async function cargar(): Promise<void> {
    try {
      if (encargado) {
        const r = await cargarInicioEncargado(api)
        etiquetas = r.etiquetas
        esperan = r
        return
      }
      const r = await cargarInicio(api)
      notas = r.notas
      etiquetas = r.etiquetas
    } catch (e) {
      // Sin conexión ya lo dice la franja.
      if (!(e instanceof ErrorApi && e.codigo === 'sin_conexion')) avisar(textoFallo(e))
    }
  }
  onMount(() => void cargar())

  async function hecha(id: number): Promise<void> {
    try {
      await notasApi.marcarHecha(id)
      notas = notas.filter((n) => n.id !== id)
    } catch (e) {
      avisar(textoFallo(e))
      await cargar()
    }
  }

  async function guardarNota(texto: string): Promise<boolean> {
    try {
      const nota = await notasApi.crearNota(texto)
      notas = [nota, ...notas]
      avisar('Nota guardada')
      return true
    } catch (e) {
      avisar(textoFallo(e, 'Sin conexión con el local. No se guardó.'))
      return false
    }
  }
</script>

<Inicio {notas} {etiquetas} {franja} {encargado} {soloNotas} {asistente} {sinPasar} {volverAlTicket} {esperan} hecha={(id) => void hecha(id)} {guardarNota} />
