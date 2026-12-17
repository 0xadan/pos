<script lang="ts">
  // Subpantalla «Compras › Leer boleta» (RF-72, RF-41, CU-03; dibujos Almacén ComprasLeerBoleta, BoletaSubir,
  // BoletaLista, BoletaLeyendo y BoletaError*). Elegís el proveedor y la foto; «Leer boleta» manda la foto a Google
  // (una sola vez: cada lectura cuenta para el tope diario) y la boleta queda en el store, que es dueño del pedido.
  // La revisión y el guardado llegan en las tandas 2 y 3. Lo que devuelve la IA es texto (RN-24): se muestra siempre como texto.
  // Plan T-PC5-09, tanda 1.
  import { onMount } from 'svelte'
  import type { ClienteBoleta } from '../../lib/boletaApi'
  import { MENSAJE_FOTO_INVALIDA, MENSAJE_FOTO_PESADA, claseErrorLectura, textoRestantes, validarFotoLocal } from '../../lib/boletaVista'
  import { hrefGestion } from '../../lib/gestion'
  import type { FichaProveedor } from '../../lib/proveedores'
  import { boletaEnCurso, descartarBoleta, errorDeFotoLocal, leerBoleta, limpiarErrorDeLectura } from '../../stores/boleta.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'

  interface Props {
    proveedores: FichaProveedor[]
    boletaApi: ClienteBoleta
  }
  let { proveedores, boletaApi }: Props = $props()

  let entrada = $state<HTMLInputElement>()
  let cargaFoto = 0

  const b = boletaEnCurso
  const clase = $derived(b.error === null ? null : claseErrorLectura(b.error.codigo))
  const bloqueado = $derived(clase?.bloquea === true)
  const puedeLeer = $derived(b.proveedorId !== null && b.foto !== null && !b.leyendo && !bloqueado)

  onMount(() => {
    // El bloqueo de un tope o de una IA apagada dura «hasta salir de la pantalla».
    limpiarErrorDeLectura()
  })

  function elegirArchivo(ev: Event): void {
    const campo = ev.currentTarget as HTMLInputElement
    const f = campo.files?.[0]
    campo.value = '' // el mismo archivo se puede volver a elegir
    if (f === undefined) return
    const falla = validarFotoLocal(f)
    if (falla !== null) {
      errorDeFotoLocal(falla === MENSAJE_FOTO_PESADA ? 'boleta_muy_grande' : 'boleta_invalida', falla)
      return
    }
    const mia = ++cargaFoto
    const lector = new FileReader()
    lector.onload = () => {
      if (mia !== cargaFoto || typeof lector.result !== 'string') return
      b.foto = { blob: f, nombre: f.name, vista: lector.result }
      if (!bloqueado) b.error = null
    }
    lector.onerror = () => {
      if (mia === cargaFoto) errorDeFotoLocal('boleta_invalida', MENSAJE_FOTO_INVALIDA)
    }
    lector.readAsDataURL(f)
  }

  function elegirProveedor(v: string): void {
    b.proveedorId = v === '' ? null : Number(v)
  }

  function leerOtra(): void {
    const proveedor = b.proveedorId
    descartarBoleta()
    b.proveedorId = proveedor
  }
</script>

<CabeceraGestion titulo="Leer boleta" miga={[{ texto: 'Compras', href: hrefGestion('compras') }, { texto: 'Leer boleta' }]}>
  {#snippet acciones()}
    {#if !b.leyendo}
      <a class="boton-gestion" href={hrefGestion('compras')}>Volver a la lista</a>
    {/if}
    {#if b.lectura === null}
      <button
        type="button"
        class="boton-gestion-primario bg-marca disabled:bg-superficie-2 disabled:text-tinta-3 disabled:opacity-100"
        data-testid="leer-boleta"
        disabled={!puedeLeer}
        onclick={() => void leerBoleta(boletaApi)}>{b.leyendo ? 'Leyendo…' : 'Leer boleta'}</button
      >
    {:else}
      <button type="button" class="boton-gestion-primario bg-marca" data-testid="leer-otra" onclick={leerOtra}>Leer otra</button>
    {/if}
  {/snippet}
</CabeceraGestion>

{#if b.error !== null && clase !== null && !b.leyendo}
  <AvisoGestion tono={clase.tono} texto={b.error.mensaje} testid="boleta-aviso" onCerrar={bloqueado ? undefined : () => (b.error = null)}>
    {#snippet accion()}
      {#if clase.cargarAMano}
        <a class="boton-fila border-current bg-superficie font-bold text-current" data-testid="boleta-cargar-a-mano" href={hrefGestion('compras', 'nueva')}>Cargar a mano</a>
      {/if}
    {/snippet}
  </AvisoGestion>
{/if}

{#if b.leyendo}
  <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.75em] rounded-[0.75em] border border-borde bg-superficie leading-[normal]" role="status" data-testid="boleta-leyendo">
    <span aria-hidden="true" class="flex size-[2.2857em] items-center justify-center rounded-full bg-info-fondo text-[1.75em] font-black text-foco">…</span>
    <div class="text-[1.5em] font-bold">Leyendo la boleta…</div>
    <div class="text-tinta-suave">Puede tardar 45 segundos.</div>
  </div>
{:else if b.lectura !== null}
  <!-- Provisorio de la tanda 1: la revisión de las líneas llega en la tanda 2. -->
  <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5em] rounded-[0.75em] border border-borde bg-superficie leading-[normal]" data-testid="boleta-leida">
    <div class="text-[1.5em] font-bold">Boleta leída</div>
    <div class="text-tinta-suave">{b.lectura.lineas.length === 1 ? '1 renglón' : `${b.lectura.lineas.length} renglones`} para revisar. {textoRestantes(b.lectura.lecturasRestantesHoy)}</div>
  </div>
{:else}
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex w-[22.5em] shrink-0 flex-col gap-[0.875em] rounded-[0.75em] border border-borde bg-superficie p-[1.25em] leading-[normal]">
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="boleta-proveedor">Proveedor</label>
        <Desplegable id="boleta-proveedor" valor={b.proveedorId === null ? '' : String(b.proveedorId)} onchange={elegirProveedor}>
          <option value="">Elegí uno</option>
          {#each proveedores as p (p.id)}
            <option value={String(p.id)}>{p.nombre}</option>
          {/each}
        </Desplegable>
      </div>
      <div class="flex flex-col">
        <span class="etiqueta-campo">Foto de la boleta</span>
        <div class="flex flex-col gap-[0.5em]">
          <button type="button" class="boton-gestion w-full" data-testid="boleta-subir-foto" onclick={() => entrada?.click()}>Subir foto</button>
        </div>
        <input bind:this={entrada} type="file" class="hidden" accept="image/jpeg,image/png" tabindex="-1" aria-label="Foto de la boleta" data-testid="boleta-foto-input" onchange={elegirArchivo} />
      </div>
      <div class="nota-gestion">Leer boleta manda la foto a Google.</div>
    </div>
    <div class="flex min-w-0 flex-1 flex-col rounded-[0.75em] border border-borde bg-superficie p-[1.25em]">
      {#if b.foto !== null}
        <div class="flex min-h-0 flex-1 items-center justify-center overflow-hidden rounded-[0.75em] bg-borde">
          <img class="size-full object-contain" src={b.foto.vista} alt="Foto de la boleta" data-testid="boleta-foto-vista" />
        </div>
      {:else}
        <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5em] rounded-[0.75em] bg-fondo leading-[normal]" data-testid="boleta-sin-foto-marco">
          <svg class="size-[1.75em] text-tinta-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <rect x="3" y="5" width="18" height="14" rx="2" /><circle cx="9" cy="10" r="1.6" /><path d="m21 16-5-5-8 8" />
          </svg>
          <span class="text-[1.125em] text-tinta-2" data-testid="boleta-sin-foto">Sin foto</span>
        </div>
      {/if}
    </div>
  </div>
{/if}
