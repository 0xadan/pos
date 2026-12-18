<script lang="ts">
  // Panel Control del Dueño (#/control; RF-45, RF-46, HU-15 @PC-6; dibujos Almacén ControlPrecios* y Auditoria*). Dos
  // pestañas: «Auditoría» (abre por defecto) y «Precios desactualizados». Solo lee: «Cambiar precio ›» abre la ficha del
  // producto y «Cambiar días» lleva a Configuración › Opciones. El lector se ignora con sonido de error (RN-15).
  import { onMount } from 'svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import PestanasConciliacion from '../components/conciliacion/PestanasConciliacion.svelte'
  import AvisosPagos from '../components/compras/agenda/AvisosPagos.svelte'
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import PanelAuditoria from '../components/auditoria/PanelAuditoria.svelte'
  import TablaPrecios from '../components/panelcontrol/TablaPrecios.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { FILAS_POR_PEDIDO, nombrePestana, PESTANAS_CONTROL, TEXTO_ERROR_PRECIOS, textoSobreTabla, type PestanaControl } from '../lib/panelControl'
  import { crearClientePrecios, type ProductoDesactualizado } from '../lib/preciosDesactualizadosApi'
  import { crearVigencia } from '../lib/vigencia'
  import { irA } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const AVISO_LECTOR = 'En esta pantalla no se puede escanear.'

  const audio = crearAudioWeb()
  const cliente = crearClientePrecios(api)
  const vigencia = crearVigencia()

  let pestana = $state<PestanaControl>('auditoria')
  let filas = $state<ProductoDesactualizado[]>([])
  let total = $state<number | null>(null)
  let dias = $state(0)
  let error = $state(false)
  let cargandoMas = $state(false)
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  async function cargar(): Promise<void> {
    const token = vigencia.nueva()
    error = false
    try {
      const r = await cliente.obtener(0, FILAS_POR_PEDIDO)
      if (!vigencia.esVigente(token)) return
      filas = r.productos
      total = r.total
      dias = r.dias
    } catch {
      if (!vigencia.esVigente(token)) return
      error = true
    }
  }

  async function verMas(): Promise<void> {
    if (cargandoMas) return
    const token = vigencia.nueva()
    cargandoMas = true
    try {
      const r = await cliente.obtener(filas.length, FILAS_POR_PEDIDO)
      if (!vigencia.esVigente(token)) return
      filas = [...filas, ...r.productos.filter((p) => !filas.some((f) => f.productoId === p.productoId))]
      total = r.total
      dias = r.dias
    } catch {
      if (!vigencia.esVigente(token)) return
      audio.error()
      error = true
    } finally {
      cargandoMas = false
    }
  }

  const pestanas = $derived(PESTANAS_CONTROL.map((p) => ({ id: p.id, nombre: p.id === 'precios' ? nombrePestana(total) : p.texto })))

  onMount(() => {
    void cargar()
    if (teclado.estado.config === null) void teclado.cargar()
    const quitar = instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: AVISO_LECTOR, marca: ++marcaAviso }
      },
    })
    return () => {
      quitar()
      vigencia.invalidar()
    }
  })
</script>

<CabeceraGestion titulo="Control" />

<AvisosPagos />

<PestanasConciliacion opciones={pestanas} elegido={pestana} onElegir={(id) => (pestana = id)} etiqueta="Control" testid="pestana-control" iguales />

{#if pestana === 'auditoria'}
  <PanelAuditoria alError={() => audio.error()} />
{:else if error}
  <AvisoGestion tono="error" texto={TEXTO_ERROR_PRECIOS} testid="control-error">
    {#snippet accion()}
      <button type="button" class="boton-fila border-current bg-transparent font-bold text-current" data-testid="control-reintentar" onclick={() => void cargar()}>Reintentar</button>
    {/snippet}
  </AvisoGestion>
{:else if total !== null}
  <div class="flex shrink-0 items-center justify-between gap-[1em]">
    {#if filas.length > 0}<div class="text-[0.9375em] text-tinta-2" data-testid="precios-sobre-tabla">{textoSobreTabla(dias)}</div>{:else}<div></div>{/if}
    <button type="button" class="boton-gestion" data-testid="cambiar-dias" onclick={() => irA('#/configuracion/precios-y-stock')}>Cambiar días</button>
  </div>
  <TablaPrecios {filas} {total} {dias} {cargandoMas} alCambiar={(id) => irA(`#/productos/${id}`)} alVerMas={() => void verMas()} />
{/if}

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
