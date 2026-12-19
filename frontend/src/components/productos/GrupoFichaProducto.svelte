<script lang="ts">
  // Grupo de precio en la ficha y en el alta (RF-93, bocetos 02, 06, 07, 07b y 08): la fila «Grupo de precio» y los modales
  // para elegir o crear un grupo (ModalElegirGrupo) y para avisar que el precio es distinto (ModalPrecioDistinto, CP-79).
  // En la ficha, sumar, crear y sacar van por la API y después se relee el producto (`alCambiar`); en el alta, la elección
  // espera en `eleccion` y se aplica al guardar el producto. El Cajero solo ve el nombre (RN-21).
  import { type EleccionGrupoAlta, type GrupoDeProducto, type PrecioYCosto } from '../../lib/grupoPrecio'
  import { formatearPantalla } from '../../lib/dinero'
  import { esPrecioDistinto, mensajeGrupo, type ClienteGruposPrecio, type GrupoConMuestra } from '../../lib/gruposPrecioApi'
  import { hrefGestion } from '../../lib/gestion'
  import { irA } from '../../stores/ruta.svelte'
  import GrupoEnFicha from './GrupoEnFicha.svelte'
  import ModalElegirGrupo from './ModalElegirGrupo.svelte'
  import ModalPrecioDistinto from './ModalPrecioDistinto.svelte'

  interface Props {
    gruposApi: ClienteGruposPrecio
    /** null en el alta. */
    productoId: number | null
    /** Grupo guardado del producto (ficha). */
    grupo: GrupoDeProducto | null
    puedeCambiar: boolean
    /** Precio y costo del producto: los guardados en la ficha, los tipeados en el alta. */
    producto: PrecioYCosto
    /** Elección del alta (todavía sin guardar). */
    eleccion?: EleccionGrupoAlta | null
    alElegirAlta?: (e: EleccionGrupoAlta | null) => void
    /** El servidor cambió el grupo del producto: hay que releerlo. */
    alCambiar?: () => void
    alError?: (mensaje: string) => void
    ocupado?: boolean
  }
  let { gruposApi, productoId, grupo, puedeCambiar, producto, eleccion = null, alElegirAlta, alCambiar, alError, ocupado = false }: Props = $props()

  let eligiendo = $state(false)
  let distinto = $state<GrupoConMuestra | null>(null)
  let trabajando = $state(false)
  let error = $state<string | null>(null)

  const enAlta = $derived(productoId === null)
  const mostrado = $derived<GrupoDeProducto | null>(
    enAlta ? (eleccion === null ? null : { id: eleccion.id ?? 0, nombre: eleccion.nombre, cantidadProductos: eleccion.cantidadProductos }) : grupo,
  )
  const textoCrear = $derived(
    producto.precioCentavos === null
      ? 'El grupo arranca con el precio y el costo de este producto.'
      : `El grupo arranca con el precio y el costo de este producto: ${formatearPantalla(producto.precioCentavos)}.`,
  )

  function cerrar(): void {
    eligiendo = false
    distinto = null
    error = null
  }

  async function sumar(g: GrupoConMuestra, confirmar: boolean): Promise<void> {
    if (productoId === null || trabajando) return
    trabajando = true
    error = null
    try {
      await gruposApi.sumar(g.id, productoId, confirmar)
      cerrar()
      alCambiar?.()
    } catch (e) {
      if (!confirmar && esPrecioDistinto(e)) {
        eligiendo = false
        distinto = g
      } else error = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  function elegir(g: GrupoConMuestra): void {
    if (enAlta) {
      alElegirAlta?.({ id: g.id, nombre: g.nombre, cantidadProductos: g.cantidadProductos, precioCentavos: g.precioVentaCentavos, costoCentavos: g.costoCentavos })
      cerrar()
    } else void sumar(g, false)
  }

  async function crear(nombre: string): Promise<void> {
    if (enAlta) {
      alElegirAlta?.({ id: null, nombre, cantidadProductos: 0, precioCentavos: null, costoCentavos: null })
      cerrar()
      return
    }
    if (productoId === null || trabajando) return
    trabajando = true
    error = null
    try {
      await gruposApi.crear(nombre, productoId)
      cerrar()
      alCambiar?.()
    } catch (e) {
      error = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  async function sacar(): Promise<void> {
    if (enAlta) {
      alElegirAlta?.(null)
      return
    }
    if (productoId === null || grupo === null || trabajando) return
    trabajando = true
    try {
      await gruposApi.sacar(grupo.id, productoId)
      alCambiar?.()
    } catch (e) {
      alError?.(mensajeGrupo(e))
    } finally {
      trabajando = false
    }
  }
</script>

<GrupoEnFicha
  grupo={mostrado}
  soloLectura={!puedeCambiar}
  elegidoSinGuardar={enAlta}
  ocupado={ocupado || trabajando}
  alSumar={() => (eligiendo = true)}
  alVer={() => grupo !== null && irA(hrefGestion('productos', 'grupos', grupo.id))}
  alSacar={() => void sacar()}
/>

{#if eligiendo}
  <ModalElegirGrupo {gruposApi} onElegir={elegir} onCrear={(n) => void crear(n)} onCerrar={cerrar} {textoCrear} {error} ocupado={trabajando} />
{/if}
{#if distinto !== null}
  <ModalPrecioDistinto
    nombreGrupo={distinto.nombre}
    productoPrecioCentavos={producto.precioCentavos}
    productoCostoCentavos={producto.costoCentavos}
    grupoPrecioCentavos={distinto.precioVentaCentavos}
    grupoCostoCentavos={distinto.costoCentavos}
    alConfirmar={() => distinto !== null && void sumar(distinto, true)}
    alCancelar={cerrar}
    ocupado={trabajando}
    {error}
  />
{/if}
