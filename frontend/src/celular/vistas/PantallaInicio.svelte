<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import { ErrorApi, type Api } from '../../lib/api'
  import { crearClienteNotasTurno, type NotaTurno } from '../../lib/notasTurnoApi'
  import type { ApiCelular } from '../lib/apiCelular'
  import { textoFallo, type Avisar } from '../lib/avisos'
  import type { Compra } from '../lib/compra'
  import { cargarInicio, cargarInicioEncargado } from '../lib/inicioCelular'
  import type { Anotaciones } from '../stores/anotaciones.svelte'
  import Inicio from './Inicio.svelte'

  let {
    compras = [],
    anotaciones,
    api,
    franja,
    avisar,
    encargado = false,
    soloNotas = false,
    asistente = false,
    sinPasar = undefined,
    volverAlTicket = undefined,
  }: { compras?: readonly Compra[]; anotaciones: Pick<Anotaciones, 'anotar' | 'subir' | 'buscar' | 'descartar' | 'porSubir'>; sinPasar?: { cantidad: number; totalCentavos: number; porError?: number }; volverAlTicket?: () => void; api: Pick<ApiCelular, 'pedir'>; franja: 'conectado' | 'sin_red'; avisar: Avisar; encargado?: boolean; asistente?: boolean; soloNotas?: boolean } = $props()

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

  // Una nota que subió sola aparece sin salir y volver.
  const notasPorSubir = $derived(anotaciones.porSubir.filter((a) => a.tipo === 'NOTA').length)
  let habia = 0
  $effect(() => {
    const subio = notasPorSubir < habia
    habia = notasPorSubir
    if (subio) untrack(() => void cargar())
  })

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
      // Siempre por la cola: si la respuesta se pierde, la nota no queda dos veces (RN-29).
      const clave = await anotaciones.anotar({ tipo: 'NOTA', nombre: texto, datos: { texto } })
      await anotaciones.subir()
      const quedo = anotaciones.buscar(clave)
      if (quedo?.motivo !== undefined) {
        avisar(quedo.motivo)
        await anotaciones.descartar(clave)
        return false
      }
      avisar(quedo ? 'Nota guardada en el celular. Sube sola' : 'Nota guardada')
      return true
    } catch (e) {
      avisar(textoFallo(e))
      return false
    }
  }
</script>

<Inicio {compras} {notas} {etiquetas} {franja} {encargado} {soloNotas} {asistente} {sinPasar} {volverAlTicket} {esperan} hecha={(id) => void hecha(id)} {guardarNota} />
