<script lang="ts">
  // «¿Cambiar el precio del grupo X?» (RF-93, CP-77, boceto 09): antes de guardar el cambio de precio o de costo de un
  // producto agrupado se muestran los productos que cambian y sus precios de antes y de después. «Cambiar los N precios»
  // manda el guardado con `confirmar_grupo`. El servidor valida igual y también pide la confirmación.
  import { formatearPantalla } from '../../lib/dinero'
  import { textoBotonCambiar, textoCantidad } from '../../lib/grupoPrecio'
  import { teclaModal } from '../configuracion/foco'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface FilaGrupo {
    /** Id del producto: es la clave de la fila (el nombre y el código se pueden repetir). */
    id?: number
    nombre: string
    codigo: string | null
    /** Precio de hoy del producto (null si no se sabe). */
    antesCentavos: number | null
    /** Costo de hoy, para cuando también cambia el costo. */
    antesCostoCentavos?: number | null
  }
  interface Props {
    nombreGrupo: string
    /** Precio nuevo; null si el cambio es solo del costo. */
    nuevoPrecioCentavos: number | null
    /** Costo nuevo; null o ausente si el costo no cambia. */
    nuevoCostoCentavos?: number | null
    /** Los productos del grupo (con su precio de hoy): son los que cambian. */
    filas: FilaGrupo[]
    /** Cantidad de productos si no se pudo traer la lista (por defecto, la de `filas`). */
    cantidad?: number
    alConfirmar: () => void
    alCancelar: () => void
    ocupado?: boolean
  }
  let { nombreGrupo, nuevoPrecioCentavos, nuevoCostoCentavos = null, filas, cantidad: total, alConfirmar, alCancelar, ocupado = false }: Props = $props()

  const cantidad = $derived(total ?? filas.length)
  const cambiaPrecio = $derived(nuevoPrecioCentavos !== null)
  const importe = (c: number | null): string => (c === null ? '—' : formatearPantalla(c))
  const que = $derived(cambiaPrecio && nuevoCostoCentavos !== null ? 'el precio y el costo' : cambiaPrecio ? 'el precio' : 'el costo')
  // Con el espacio adelante: Svelte recorta el blanco entre «.» y un bloque {#if}.
  const costoPasa = ' El costo pasa a '
  const etiquetas = $derived(cantidad === 1 ? ' Se manda su etiqueta a imprimir.' : ` Se mandan sus ${cantidad} etiquetas a imprimir.`)
  const nuevo = $derived(cambiaPrecio ? nuevoPrecioCentavos : (nuevoCostoCentavos ?? null))

  let dialogo = $state<HTMLDivElement>()
  let botonCancelar = $state<HTMLButtonElement>()
  // El foco empieza en «Cancelar»: Enter no cambia precios sin querer.
  $effect(() => {
    if (botonCancelar) botonCancelar.focus()
    else dialogo?.focus()
  })
</script>

<MarcoModal
  titulo="¿Cambiar {cambiaPrecio ? 'el precio' : 'el costo'} del grupo {nombreGrupo}?"
  onCerrar={alCancelar}
  ariaCerrar="Cerrar"
  tamano="max-w-[42.5em]"
  testid="modal-confirmar-grupo"
  claseCuerpo="flex flex-col gap-[0.875em] overflow-y-auto px-[1.5em] py-[1.25em]"
  bind:dialogo
  onkeydown={(ev) => teclaModal(ev, dialogo, alCancelar, ocupado)}
>
  <p class="m-0 text-[1.125em] leading-[1.4444]" data-testid="confirmar-grupo-texto">
    Vas a cambiar {que} de <b>{textoCantidad(cantidad)}</b> a <b>{importe(nuevo)}</b>.{#if cambiaPrecio && nuevoCostoCentavos !== null}{costoPasa}<b>{importe(nuevoCostoCentavos)}</b>.{/if}{#if cambiaPrecio}{etiquetas}{/if}
  </p>
  {#if filas.length > 0}
    <ul class="m-0 shrink-0 list-none overflow-y-auto rounded-[0.75em] border border-borde p-0" data-testid="confirmar-grupo-lista">
      {#each filas as f, i (f.id ?? `${i}-${f.codigo ?? f.nombre}`)}
        <li class="flex min-h-[3.25em] items-center gap-[0.75em] border-b border-superficie-2 px-[1em] py-[0.375em] leading-[normal] last:border-b-0" data-testid="confirmar-grupo-fila">
          <span class="min-w-0 flex-1 truncate"><b>{f.nombre}</b>{#if f.codigo}<span class="num ml-[0.375em] text-[0.875em] text-tinta-2">· {f.codigo}</span>{/if}</span>
          <span class="num text-[0.9375em] text-tinta-2">{importe(cambiaPrecio ? f.antesCentavos : (f.antesCostoCentavos ?? null))} →</span>
          <b class="num text-[1.125em] font-extrabold">{importe(nuevo)}</b>
        </li>
      {/each}
    </ul>
  {/if}
  {#snippet pie()}
    <button type="button" class="boton-secundario boton-18" bind:this={botonCancelar} onclick={alCancelar}>Cancelar</button>
    <button type="button" class="boton-primario boton-18" data-testid="cambiar-grupo" disabled={ocupado} onclick={alConfirmar}>{textoBotonCambiar(cantidad)}</button>
  {/snippet}
</MarcoModal>
