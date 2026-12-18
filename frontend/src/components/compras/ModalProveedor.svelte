<script lang="ts">
  // Alta y edición de proveedor en un modal (RF-66; T-DIS-06 carril B, boceto ProveedorEditar, 760×520; base lienzo
  // Proveedor). La ✕ y Esc hacen lo que hacía «Cancelar». El backend valida igual.
  import { onMount } from 'svelte'
  import { otrosPbDeTexto, type EstadoCosto } from '../../lib/costoImpuestos'
  import { pbAEntrada } from '../../lib/formProducto'
  import { MENSAJE_OTROS, ubicarErrorProveedor } from '../../lib/impuestosBoleta'
  import { PREFERENCIA_IMPUESTOS_DEFECTO, type ClienteProveedoresABM, type DatosProveedor } from '../../lib/proveedores'
  import SelectorImpuestos from '../costo/SelectorImpuestos.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { mensajeError } from './errores'

  interface Props {
    /** null: alta. */
    id: number | null
    datos: DatosProveedor
    proveedoresApi: ClienteProveedoresABM
    alGuardar: () => void
    alCerrar: () => void
  }
  let { id, datos, proveedoresApi, alGuardar, alCerrar }: Props = $props()

  const CAMPOS: Array<{ clave: Exclude<keyof DatosProveedor, 'impuestos'>; texto: string; largo: number }> = [
    { clave: 'nombre', texto: 'Nombre', largo: 100 },
    { clave: 'cuit', texto: 'CUIT (opcional)', largo: 13 },
    { clave: 'telefono', texto: 'Teléfono (opcional)', largo: 40 },
    { clave: 'contacto', texto: 'Contacto (opcional)', largo: 100 },
    { clave: 'diasVisita', texto: 'Días de visita (opcional)', largo: 100 },
    { clave: 'notas', texto: 'Notas (opcional)', largo: 500 },
  ]

  // svelte-ignore state_referenced_locally
  let campos = $state<DatosProveedor>({ ...datos })
  // «Cómo pasa los precios» (RF-92): se usa al cargar sus compras. Sin dato previo, «Ya es el precio final».
  // svelte-ignore state_referenced_locally
  const pref = datos.impuestos ?? PREFERENCIA_IMPUESTOS_DEFECTO
  let costo = $state<EstadoCosto>({ modo: pref.costoSinImpuestos ? 'SUMAR' : 'FINAL', ivaPb: pref.ivaPb, otros: pbAEntrada(pref.otrosImpuestosPb), neto: '' })
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  let primero = $state<HTMLInputElement>()

  // El error de los impuestos va debajo de su campo; se decide por el origen (la validación del bloque), nunca por el
  // texto: un error del backend (CUIT, nombre…) va siempre al pie.
  let origenImpuestos = $state(false)
  const ubicado = $derived(ubicarErrorProveedor(error, origenImpuestos))
  const errorImpuestos = $derived(ubicado.selector)

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (ocupado) return
    error = null
    origenImpuestos = false
    // Un porcentaje que no se entiende o pasa del 100 % no sale al backend (que lo rechazaría igual).
    const otros = otrosPbDeTexto(costo.otros)
    if (costo.modo === 'SUMAR' && (otros === null || otros > 10_000)) {
      origenImpuestos = true
      error = MENSAJE_OTROS
      return
    }
    ocupado = true
    try {
      await proveedoresApi.guardar(id, {
        ...campos,
        impuestos: { costoSinImpuestos: costo.modo === 'SUMAR', ivaPb: costo.ivaPb, otrosImpuestosPb: otros ?? 0 },
      })
      alGuardar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      ocupado = false
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      if (!ocupado) alCerrar()
    }
  }

  onMount(() => primero?.focus())
</script>

<!-- Esc en la ventana: el foco puede quedar fuera del diálogo (un botón que se deshabilita). -->
<svelte:window onkeydown={alTeclear} />

<MarcoModal
  titulo={id === null ? 'Nuevo proveedor' : 'Editar proveedor'}
  onCerrar={alCerrar}
  tamano="h-[42.5em] max-w-[47.5em]"
  ariaCerrar="Volver a Proveedores"
  testid="modal-proveedor"
  cerrarDeshabilitado={ocupado}
>
  <form id="form-proveedor" class="grid grid-cols-2 gap-[0.875em]" onsubmit={(ev) => void guardar(ev)}>
    {#each CAMPOS as c, i (c.clave)}
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="prov-{c.clave}">{c.texto}</label>
        {#if i === 0}
          <input
            id="prov-{c.clave}"
            bind:this={primero}
            class="campo-chico h-[2.8em]"
            type="text"
            autocomplete="off"
            maxlength={c.largo}
            value={campos[c.clave] ?? ''}
            oninput={(ev) => (campos[c.clave] = ev.currentTarget.value)}
          />
        {:else}
          <input
            id="prov-{c.clave}"
            class="campo-chico h-[2.8em]"
            type="text"
            autocomplete="off"
            maxlength={c.largo}
            value={campos[c.clave] ?? ''}
            oninput={(ev) => (campos[c.clave] = ev.currentTarget.value)}
          />
        {/if}
      </div>
    {/each}
    <div class="col-span-2 flex flex-col gap-[0.875em]" data-testid="proveedor-impuestos">
      <div class="flex items-baseline justify-between gap-[1em]">
        <span class="etiqueta-campo m-0" id="prov-impuestos-rotulo">Cómo pasa los precios</span>
        <span class="text-[0.875em] text-tinta-2">Se usa al cargar sus compras.</span>
      </div>
      <SelectorImpuestos bind:estado={costo} error={errorImpuestos} errorEnOtros={errorImpuestos !== null} alCambiar={() => {
          if (origenImpuestos) error = null
        }} idBase="prov" />
    </div>
  </form>
  {#if ubicado.pie}
    <p class="text-[0.9375em] font-semibold text-error" role="alert">✕ {ubicado.pie}</p>
  {/if}

  {#snippet pie()}
    <button type="submit" form="form-proveedor" class="boton-primario" disabled={ocupado}>{ocupado ? 'Guardando…' : 'Guardar'}</button>
  {/snippet}
</MarcoModal>
