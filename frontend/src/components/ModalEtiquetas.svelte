<script lang="ts">
  // Modal de la cola de etiquetas (Alt+E; RF-13, RF-15, RN-15) como el lienzo Etiquetas (T-DIS-04 carril D):
  // 820×560, precio anterior tachado y nuevo, «Quitar de la lista» y «Imprimir N etiquetas» en el pie. Reusa
  // ColaEtiquetas. Es un modal 'campo_codigo': la caja le pasa cada lectura
  // del lector con agregarCodigo (no toca el ticket). Con «Sumar un producto»
  // vacío, Enter imprime las tildadas y Supr descarta la enfocada (o la
  // primera); Esc y Alt+V cierran (los maneja la caja). Plan T-PC1-20, tanda D.
  // T-PC6-18 (RF-16, ADR 0068): para el Dueño el modal se llama «Etiquetas y carteles» (620 de alto) y suma la
  // pestaña «Carteles» (ColaCarteles). Enter, Supr y el lector valen solo en «Etiquetas»; en «Carteles» una lectura
  // se ignora con sonido de error (RN-15). El Cajero ve la cola de etiquetas de siempre.
  // T-DIS-12 (propuesta 0058): es el único modal de la cola. `variante="caja"` (Alt+E: la caja le pasa la lectura, Enter,
  // Supr y Esc) o `variante="gestion"` («Etiquetas · N» de Productos: Productos le pasa la lectura y el modal cierra con
  // Esc o Alt+V). En las dos el Dueño ve «Etiquetas y carteles».
  import { onMount, tick } from 'svelte'
  import { crearClienteEtiquetas, textoImprimirEtiquetas, type ClienteEtiquetas } from '../lib/etiquetasApi'
  import { crearClienteCarteles } from '../lib/cartelesApi'
  import { crearClienteModelosEtiqueta } from '../lib/modelosEtiquetaApi'
  import { textoPestana } from '../lib/colaCarteles'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../lib/volver'
  import { api } from '../stores/sesion.svelte'
  import { operador } from '../stores/operador.svelte'
  import ColaCarteles from './carteles/ColaCarteles.svelte'
  import Segmentado from './marco/Segmentado.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import ColaEtiquetas from './productos/ColaEtiquetas.svelte'
  import ModelosEtiqueta from './productos/ModelosEtiqueta.svelte'

  interface Props {
    onCerrar: () => void
    variante?: 'caja' | 'gestion'
    /** Cliente de etiquetas (Productos pasa el suyo); sin él se arma uno con la API de la sesión. */
    etiquetasApi?: ClienteEtiquetas
    /** Cantidad de etiquetas pendientes cada vez que cambia la cola (Productos la muestra en «Etiquetas · N»). */
    alCambiar?: (pendientes: number) => void
  }
  let { onCerrar, variante = 'caja', etiquetasApi: etiquetasApiProp, alCambiar }: Props = $props()

  const esCaja = $derived(variante === 'caja')
  // svelte-ignore state_referenced_locally
  const etiquetasApi = etiquetasApiProp ?? crearClienteEtiquetas(api)
  const modelosApi = crearClienteModelosEtiqueta(api)
  let cola:
    | {
        enfocarCampo(): void
        agregarCodigo(c: string): Promise<void>
        descartarEnFoco(): Promise<void>
        campoVacio(): boolean
        confirmarEnter(): Promise<void>
        quitarTildadas(): Promise<void>
        imprimirTildadas(): Promise<void>
        recargarModelos(): Promise<void>
        limpiarBusqueda(): boolean
      }
    | undefined = $state()
  // «Modelos» (RF-15, T-PC6-21; solo el Dueño): mientras está abierto, la lectura se ignora con sonido de error, Enter
  // y Esc son del modal de modelos y Supr no descarta etiquetas (RN-15, modales).
  let modelosAbierto = $state(false)
  let modelosRef: { volver(): boolean; confirmar(): void } | undefined = $state()
  let nTildadas = $state(0)
  let ocupada = $state(false)

  const cartelesApi = crearClienteCarteles(api, globalThis.fetch.bind(globalThis))
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  let pestana = $state<'etiquetas' | 'carteles'>('etiquetas')
  let nEtiquetas = $state(0)
  let nCarteles = $state(0)
  const enEtiquetas = $derived(!esDueno || pestana === 'etiquetas')

  /** Devuelve false si la lectura se ignoró (pestaña Carteles): la caja hace sonar el error (RN-15). */
  export async function agregarCodigo(c: string): Promise<boolean> {
    if (!enEtiquetas || modelosAbierto) return false
    await cola?.agregarCodigo(c)
    cola?.enfocarCampo()
    return true
  }

  export async function confirmar(): Promise<void> {
    if (modelosAbierto) {
      modelosRef?.confirmar()
      return
    }
    if (!enEtiquetas) {
      // En «Carteles» Enter activa el botón enfocado (pestaña, chip, Reintentar, Descartar), como el espacio.
      const f = document.activeElement
      if (f instanceof HTMLButtonElement && !f.disabled) f.click()
      return
    }
    await cola?.confirmarEnter()
    cola?.enfocarCampo()
  }

  export async function descartarEnFoco(): Promise<void> {
    if (!enEtiquetas || modelosAbierto) return
    await cola?.descartarEnFoco()
  }

  /**
   * Esc o Alt+V: con «Modelos» abierto lo cierra de a un modal; con una búsqueda por nombre escrita la borra (T-DIS-14).
   * Devuelve true si usó la tecla.
   */
  export function volver(): boolean {
    if (modelosAbierto) return modelosRef?.volver() ?? false
    return enEtiquetas ? (cola?.limpiarBusqueda() ?? false) : false
  }

  // Esc o Alt+V en «gestion», como los demás modales; si otro oyente ya la usó, no cierra. En la caja las maneja ella.
  function alTeclear(ev: KeyboardEvent): void {
    if (esCaja || teclaUsada(ev) || ev.repeat) return
    if (esTeclaVolver(ev)) {
      usarTecla(ev)
      if (modelosAbierto) modelosRef?.volver()
      else if (!volver()) onCerrar()
    }
  }

  function cerrarModelos(): void {
    modelosAbierto = false
    void cola?.recargarModelos()
    void tick().then(() => cola?.enfocarCampo())
  }

  /** En «Carteles» no hay campo de código: Supr no descarta etiquetas (devuelve false). */
  export function campoVacio(): boolean {
    return enEtiquetas && !modelosAbierto ? (cola?.campoVacio() ?? true) : false
  }

  function elegirPestana(p: 'etiquetas' | 'carteles'): void {
    pestana = p
    if (p === 'etiquetas') void tick().then(() => cola?.enfocarCampo())
  }

  const pestanas = $derived([
    { id: 'etiquetas' as const, nombre: textoPestana('Etiquetas', nEtiquetas) },
    { id: 'carteles' as const, nombre: textoPestana('Carteles', nCarteles) },
  ])

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    void tick().then(() => cola?.enfocarCampo())
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })
</script>

  {#snippet pieEtiquetas()}
    <button
      type="button"
      tabindex={esCaja ? -1 : undefined}
      class="boton-secundario"
      disabled={ocupada || nTildadas === 0}
      onmousedown={(ev) => esCaja && ev.preventDefault()}
      onclick={() => void cola?.quitarTildadas().then(() => cola?.enfocarCampo())}>Quitar de la lista</button
    >
    <button
      type="button"
      tabindex={esCaja ? -1 : undefined}
      class="boton-primario"
      disabled={ocupada || nTildadas === 0}
      onmousedown={(ev) => esCaja && ev.preventDefault()}
      onclick={() => void cola?.imprimirTildadas().then(() => cola?.enfocarCampo())}>{textoImprimirEtiquetas(nTildadas)}</button
    >
{/snippet}

<svelte:window onkeydown={alTeclear} />

<MarcoModal
  titulo={esDueno ? 'Etiquetas y carteles' : 'Etiquetas pendientes'}
  idTitulo={esCaja ? 'titulo-etiquetas' : 'titulo-etiquetas-gestion'}
  {onCerrar}
  ariaCerrar={esCaja ? undefined : 'Cerrar'}
  pie={enEtiquetas ? pieEtiquetas : undefined}
  tamano={esDueno ? 'h-[38.75em] max-w-[51.25em]' : 'h-[35em] max-w-[51.25em]'}
  testid={esCaja ? 'modal-etiquetas' : 'modal-etiquetas-gestion'}
>
  {#if esDueno}
    <Segmentado opciones={pestanas} elegido={pestana} etiqueta="Etiquetas o carteles" testid="pestanas-etiquetas" onElegir={elegirPestana} />
  {/if}
  <div class={enEtiquetas ? 'contents' : 'hidden'}>
    <ColaEtiquetas bind:this={cola} {etiquetasApi} {modelosApi} {esDueno} onModelos={() => (modelosAbierto = true)} {variante} bind:nTildadas bind:ocupada alCambiar={(n) => { nEtiquetas = n; alCambiar?.(n) }} />
  </div>
  {#if esDueno}
    <div class={enEtiquetas ? 'hidden' : 'flex min-h-0 flex-1 flex-col'}>
      <ColaCarteles {cartelesApi} alCambiar={(n) => (nCarteles = n)} />
    </div>
  {/if}
</MarcoModal>
{#if esDueno && modelosAbierto}
  <ModelosEtiqueta bind:this={modelosRef} {modelosApi} onVolver={cerrarModelos} />
{/if}
