<script lang="ts">
  // Cuerpo de Informes › Control (#/informes/control[/<sub>]; RF-45, RF-46, RF-76, HU-15, HU-19; T-DIS-19: «Control»
  // dejó la barra de Gestión y es solo una pestaña de Informes). Tres subpestañas: «Eventos» (el informe de control,
  // abre por defecto), «Auditoría» y «Precios desactualizados». Solo lee: «Cambiar precio ›» abre la ficha del
  // producto y «Cambiar días» lleva a Configuración › Precios y stock. El lector lo atiende `Informes` (sonido de error).
  import { onMount } from 'svelte'
  import ModalInformeControl from '../components/ModalInformeControl.svelte'
  import PestanasConciliacion from '../components/conciliacion/PestanasConciliacion.svelte'
  import AvisosPagos from '../components/compras/agenda/AvisosPagos.svelte'
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import PanelAuditoria from '../components/auditoria/PanelAuditoria.svelte'
  import TablaPrecios from '../components/panelcontrol/TablaPrecios.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { FILAS_POR_PEDIDO, nombrePestana, PESTANAS_CONTROL, pestanaControlDe, TEXTO_ERROR_PRECIOS, textoSobreTabla, type PestanaControl } from '../lib/panelControl'
  import { hrefGestion } from '../lib/gestion'
  import { crearClientePrecios, type ProductoDesactualizado } from '../lib/preciosDesactualizadosApi'
  import { crearVigencia } from '../lib/vigencia'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'

  const audio = crearAudioWeb()
  const cliente = crearClientePrecios(api)
  const vigencia = crearVigencia()

  // La subpestaña vive en la ruta: #/informes/control/auditoria (partes = ['control', 'auditoria']).
  const pestana = $derived(pestanaControlDe(ruta.partes))
  let filas = $state<ProductoDesactualizado[]>([])
  let total = $state<number | null>(null)
  let dias = $state(0)
  let error = $state(false)
  let cargandoMas = $state(false)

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

  function elegirPestana(id: PestanaControl): void {
    irA(id === 'eventos' ? hrefGestion('informes', 'control') : hrefGestion('informes', 'control', id))
  }

  onMount(() => {
    void cargar()
    return () => vigencia.invalidar()
  })
</script>

<AvisosPagos />

<PestanasConciliacion opciones={pestanas} elegido={pestana} onElegir={elegirPestana} etiqueta="Control" testid="pestana-control" iguales />

{#if pestana === 'eventos'}
  <ModalInformeControl enPagina onCerrar={() => irA('#/')} />
{:else if pestana === 'auditoria'}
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
