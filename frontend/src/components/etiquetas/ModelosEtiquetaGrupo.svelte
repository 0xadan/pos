<script lang="ts">
  // Grupo «De etiqueta» de «Modelos» (T-DIS-18, propuestas 0061 y 0068, RF-15, T-PC6-21 tanda 4): tarjetas con la miniatura, el
  // nombre, «Usar siempre», «Probar» y el tacho (no en la clásica), y «+ Subir un modelo». Los del sistema eliminados quedan
  // abajo, con «Volver a poner» (ADR 0082). Solo el Dueño. Mientras uno está abierto, el lector se ignora (RN-15, modales).
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { descripcionModelo, muestraDe } from '../../lib/etiquetaModeloMuestra'
  import { soloPesables, type ClienteModelosEtiqueta, type ModeloConSvg, type ModeloEtiqueta } from '../../lib/modelosEtiquetaApi'
  import { crearClienteProductos } from '../../lib/productosApi'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import { api } from '../../stores/sesion.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import ModelosEliminados from './ModelosEliminados.svelte'
  import TarjetaModeloGrande from './TarjetaModeloGrande.svelte'
  import ProbarModeloEtiqueta from '../productos/ProbarModeloEtiqueta.svelte'
  import SubirModeloEtiqueta from '../productos/SubirModeloEtiqueta.svelte'
  import VistaEtiquetaModelo from '../productos/VistaEtiquetaModelo.svelte'

  interface Props {
    modelosApi: ClienteModelosEtiqueta
  }
  let { modelosApi }: Props = $props()

  const TOPE = 20
  const productosApi = crearClienteProductos(api)

  type Sub = { tipo: 'subir' } | { tipo: 'probar'; modelo: ModeloEtiqueta } | { tipo: 'eliminar'; modelo: ModeloEtiqueta }
  let modelos = $state<ModeloConSvg[]>([])
  let eliminados = $state<ModeloEtiqueta[]>([])
  let ocupado = $state(false)
  let cargando = $state(true)
  let error = $state(false)
  let sub = $state<Sub | null>(null)
  let aviso = $state<{ tono: 'ok' | 'aviso'; titulo: string; resto: string } | null>(null)

  const subidos = $derived(modelos.filter((m) => !m.clasica && m.fabrica === undefined).length)

  async function cargar(): Promise<void> {
    cargando = true
    error = false
    try {
      const [lista, sacados] = await Promise.all([modelosApi.listar(), modelosApi.eliminados()])
      eliminados = sacados
      // El SVG de cada uno para la miniatura; si uno no se puede leer, se muestra sin dibujo.
      modelos = await Promise.all(
        lista.map((m) => (m.clasica ? Promise.resolve({ ...m, svg: null }) : modelosApi.ver(m.id).catch(() => ({ ...m, svg: null })))),
      )
    } catch {
      error = true
    } finally {
      cargando = false
    }
  }

  function cerrarSub(): void {
    sub = null
  }

  /** Esc (o Alt+V): con la elección de producto abierta (Subir o Probar) solo la cancela; si no, cierra el modal de arriba. */
  function volver(): void {
    const cancelarEleccion = document.querySelector<HTMLButtonElement>('[data-testid="elegir-producto-modelo"] [data-cancelar-eleccion]')
    if (cancelarEleccion) cancelarEleccion.click()
    else cerrarSub()
  }

  /** Enter: activa el botón enfocado; si no hay, la acción principal del modal de arriba (nunca «Dar de baja»). */
  function confirmar(): void {
    // Con la elección de producto abierta, Enter nunca activa el botón primario de abajo (imprimir o guardar).
    if (document.querySelector('[data-testid="elegir-producto-modelo"]')) return
    const f = document.activeElement
    if (f instanceof HTMLButtonElement && !f.disabled) {
      f.click()
      return
    }
    const dialogos = Array.from(document.querySelectorAll<HTMLElement>('[role="dialog"]'))
    const ultimo = dialogos[dialogos.length - 1]
    const prim = ultimo?.querySelector<HTMLButtonElement>('button[data-primario]')
    if (prim && !prim.disabled) prim.click()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (sub === null || teclaUsada(ev) || ev.repeat) return
    if (esTeclaVolver(ev)) {
      usarTecla(ev)
      volver()
    } else if (ev.key === 'Enter' && !(ev.target instanceof HTMLTextAreaElement)) {
      ev.preventDefault()
      confirmar()
    }
  }

  function textoSub(m: ModeloEtiqueta): string {
    return soloPesables(m) ? 'Solo para pesables (por kilo)' : m.para_pesables ? 'También para pesables (por kilo)' : ''
  }

  function falla(e: unknown, si: string): void {
    aviso = { tono: 'aviso', titulo: e instanceof ErrorApi ? e.message : si, resto: '' }
  }

  async function eliminar(m: ModeloEtiqueta): Promise<void> {
    if (ocupado) return
    ocupado = true
    try {
      await modelosApi.baja(m.id)
      aviso = { tono: 'ok', titulo: `Se eliminó «${m.nombre}».`, resto: m.fabrica !== undefined ? 'Quedó abajo, en «Eliminados».' : '' }
      await cargar()
    } catch (e) {
      falla(e, 'No se pudo eliminar el modelo.')
    } finally {
      cerrarSub()
      ocupado = false
    }
  }

  async function restaurar(id: number): Promise<void> {
    if (ocupado) return
    ocupado = true
    try {
      const m = await modelosApi.restaurar(id)
      aviso = { tono: 'ok', titulo: `Volvió «${m.nombre}».`, resto: '' }
      await cargar()
    } catch (e) {
      falla(e, 'No se pudo volver a poner el modelo.')
    } finally {
      ocupado = false
    }
  }

  let fijando = $state(false)
  async function usarSiempre(m: ModeloEtiqueta): Promise<void> {
    if (fijando) return
    fijando = true
    try {
      await modelosApi.predeterminado(m.id)
      modelos = modelos.map((x) => ({ ...x, predeterminado: x.id === m.id }))
      aviso = { tono: 'ok', titulo: `Desde ahora se usa «${m.nombre}».`, resto: '' }
    } catch (e) {
      aviso = { tono: 'aviso', titulo: e instanceof ErrorApi ? e.message : 'No se pudo cambiar el modelo.', resto: '' }
    } finally {
      fijando = false
    }
  }

  function subir(): void {
    if (subidos >= TOPE) {
      aviso = { tono: 'aviso', titulo: `Ya hay ${TOPE} modelos.`, resto: 'Eliminá uno para subir otro.' }
      return
    }
    aviso = null
    sub = { tipo: 'subir' }
  }

  onMount(() => {
    void cargar()
  })
</script>

<svelte:window onkeydown={alTeclear} />

<section aria-label="Modelos de etiqueta" data-testid="modelos-etiqueta-grupo">
  <h2 class="m-0 mb-[0.5em] text-[0.8125em] font-bold tracking-[0.08em] text-tinta-2 uppercase">De etiqueta</h2>
  {#if aviso}
    <div
      class="mb-[0.75em] flex min-h-[3.25em] flex-none items-center gap-[0.75em] rounded-[0.75em] border py-[0.25em] pr-[0.25em] pl-[0.75em] {aviso.tono === 'ok'
        ? 'border-exito-borde bg-exito-fondo text-exito-texto'
        : 'border-aviso-borde bg-aviso-fondo text-aviso-texto'}"
      role="status"
      data-testid="aviso-modelos"
    >
      <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full font-black text-white {aviso.tono === 'ok' ? 'bg-exito' : 'bg-aviso'}" aria-hidden="true"
        >{aviso.tono === 'ok' ? '✓' : '!'}</span
      >
      <span class="min-w-0 flex-1 py-[0.25em] text-[0.9375em]"><b>{aviso.titulo}</b> {aviso.resto}</span>
      <button type="button" class="h-[2.75em] w-[2.75em] flex-none rounded-[0.5em] text-[1.125em]" aria-label="Cerrar aviso" onclick={() => (aviso = null)}>✕</button>
    </div>
  {/if}
  {#if cargando}
    <p class="text-tinta-2" data-testid="modelos-cargando">Cargando los modelos…</p>
  {:else if error}
    <div class="flex items-center gap-[1em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[1.25em] py-[0.875em] text-error-texto" role="alert" data-testid="modelos-error">
      <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
      <span class="font-bold">No se pudieron cargar los modelos.</span>
      <button type="button" class="boton-secundario" onclick={() => void cargar()}>Reintentar</button>
    </div>
  {:else}
    <div class="grid grid-cols-4 gap-[1em]" data-testid="lista-modelos">
      {#each modelos as m (m.id)}
        <TarjetaModeloGrande
          nombre={m.nombre}
          siempre={m.predeterminado ? 'La que se usa siempre' : null}
          descripcion={descripcionModelo(m)}
          nota={textoSub(m)}
          verboProbar={m.clasica ? 'Ver' : 'Probar'}
          deshabilitado={fijando || ocupado}
          testid="modelo"
          onUsarSiempre={m.predeterminado ? undefined : () => void usarSiempre(m)}
          onProbar={() => (sub = { tipo: 'probar', modelo: m })}
          onEliminar={m.clasica ? undefined : () => (sub = { tipo: 'eliminar', modelo: m })}
        >
          <div class="flex max-h-full w-full justify-center text-[0.8em]">
            <VistaEtiquetaModelo svg={m.svg} alto={m.alto_px} datos={muestraDe(m)} alt={`Modelo ${m.nombre}`} testid="modelo-miniatura" />
          </div>
        </TarjetaModeloGrande>
      {/each}
      <button
        type="button"
        class="flex min-h-[13em] flex-col items-center justify-center rounded-[1em] border-2 border-dashed border-marca-suave bg-suave text-[1.125em] font-bold"
        data-testid="modelos-subir"
        onclick={subir}
      >
        <span class="block text-[1.9em] leading-none font-normal" aria-hidden="true">+</span>Subir un modelo
      </button>
    </div>
    <ModelosEliminados modelos={eliminados.map((m) => ({ clave: String(m.id), nombre: m.nombre }))} deshabilitado={ocupado} testid="modelos-etiqueta-eliminados" onRestaurar={(c) => void restaurar(Number(c))} />
  {/if}
</section>

{#if sub?.tipo === 'subir'}
  <SubirModeloEtiqueta
    {modelosApi}
    {productosApi}
    onVolver={cerrarSub}
    onGuardado={(m) => {
      cerrarSub()
      aviso = { tono: 'ok', titulo: `Se guardó «${m.nombre}».`, resto: '' }
      void cargar()
    }}
  />
{:else if sub?.tipo === 'probar'}
  <ProbarModeloEtiqueta
    modelo={sub.modelo}
    {modelosApi}
    {productosApi}
    onVolver={cerrarSub}
    onPredeterminado={(m) => {
      aviso = { tono: 'ok', titulo: `Desde ahora se usa «${m.nombre}».`, resto: '' }
      void cargar()
    }}
  />
{:else if sub?.tipo === 'eliminar'}
  {@const objetivo = sub.modelo}
  <ModalConfirmarSimple
    titulo={`¿Eliminar «${objetivo.nombre}»?`}
    texto={objetivo.fabrica !== undefined ? 'Deja de aparecer entre los modelos. Lo podés volver a poner cuando quieras.' : 'Se elimina para siempre. Para usarlo de nuevo hay que volver a subir el archivo.'}
    detalle={objetivo.predeterminado ? 'Es el que se usa siempre: vuelve a usarse la etiqueta clásica.' : 'Las etiquetas que ya salieron no cambian.'}
    verbo="Eliminar modelo"
    peligro
    {ocupado}
    testid="modal-eliminar-modelo"
    alCerrar={cerrarSub}
    alConfirmar={() => void eliminar(objetivo)}
  />
{/if}
