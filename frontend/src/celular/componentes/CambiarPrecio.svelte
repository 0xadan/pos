<script lang="ts">
  // Hoja «Cambiar precio» (láminas 04b y 04d). El backend decide: acá se pide con el precio que se estaba viendo.
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { centavosAEntrada } from '../../lib/dinero'
  import { imprimirYa, textoFallo, SIN_IMPRIMIR, type Avisar } from '../lib/avisos'
  import { ganancia, plata, precioVisible, type Ficha } from '../lib/fichaCelular'
  import type { ProductosCelular } from '../lib/productosCelular'
  import { leerMonto } from '../lib/montoCampo'
  import CampoMonto from './CampoMonto.svelte'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'
  import Llave from './Llave.svelte'

  let {
    ficha,
    productos,
    avisar,
    cerrar,
    cambio,
  }: {
    ficha: Ficha
    productos: ProductosCelular
    avisar: Avisar
    cerrar: () => void
    /** El precio (o la ficha) cambió: hay que volver a leer. */
    cambio: () => void
  } = $props()

  // El precio que se estaba viendo al abrir la hoja.
  // svelte-ignore state_referenced_locally
  let visto = $state(ficha.precio ?? 0)
  let texto = $state('')
  let imprimir = $state(true)
  let guardando = $state(false)
  let error = $state<string | null>(null)
  let otro = $state<{ usuario: string; precio: number } | null>(null)
  let confirmarGrupo = $state(false)
  let preguntaGrupo = $state(false)

  const precio = $derived(leerMonto(texto))
  const valido = $derived(precio !== null && precio > 0)
  const delGrupo = $derived(ficha.grupo !== null && ficha.grupo.cantidad > 1 ? ficha.grupo : null)

  /** Lo calcula el servidor; se ve y se puede corregir antes de guardar. Sin respuesta el precio no cambia. */
  let calculando = $state(false)
  async function subir(pct: number): Promise<void> {
    if (calculando || guardando) return
    calculando = true
    error = null
    try {
      texto = centavosAEntrada(await productos.precioSubido(ficha.id, pct * 100, visto))
    } catch (e) {
      error = textoFallo(e, 'Sin conexión con el local. El precio no cambió.')
    } finally {
      calculando = false
    }
  }

  // El sugerido es del Dueño: sin costo, o para el Encargado, no se pide nada.
  let sugerido = $state<number | null>(null)
  onMount(() => void productos.precioSugerido(ficha.conGanancia ? ficha.costo : null, ficha.categoriaId).then((p) => (sugerido = p)))

  async function guardar(): Promise<void> {
    if (!valido || precio === null || guardando || calculando) return
    if (delGrupo && !confirmarGrupo) {
      preguntaGrupo = true
      return
    }
    guardando = true
    error = null
    const nuevo = precio
    const grupo = ficha.grupo !== null
    // «Deshacer» puede tocarse con la hoja ya cerrada.
    const productoId = ficha.id
    const volvio = cambio
    try {
      const r = await productos.cambiarPrecio({
        productoId: ficha.id,
        precioCentavos: nuevo,
        precioVistoCentavos: visto,
        // Un grupo de uno solo no tiene nada que preguntar.
        confirmarGrupo: grupo && (confirmarGrupo || !delGrupo),
      })
      if (r.productosCambiados === 0) {
        avisar('El precio ya era ese.')
      } else {
        const salida = !imprimir || r.etiquetaIds.length === 0 ? '' : await imprimirYa(productos, r.etiquetaIds)
        const volver = () => {
          productos
            .cambiarPrecio({ productoId, precioCentavos: r.precioAntesCentavos, precioVistoCentavos: nuevo, confirmarGrupo: grupo })
            .then(
              () => {
                avisar(`Volvió a ${plata(r.precioAntesCentavos)}`)
                volvio()
              },
              (e) => avisar(textoFallo(e, 'Sin conexión con el local. El precio no se cambió.')),
            )
        }
        avisar(salida === null ? SIN_IMPRIMIR : salida || 'Precio guardado', volver)
      }
      cambio()
      cerrar()
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'precio_cambio' && typeof e.detalle.precio_actual_centavos === 'number') {
        visto = e.detalle.precio_actual_centavos
        otro = { usuario: typeof e.detalle.usuario === 'string' ? e.detalle.usuario : '', precio: visto }
        cambio()
      } else if (e instanceof ErrorApi && e.codigo === 'confirmar_grupo' && ficha.grupo !== null) {
        preguntaGrupo = true
      } else {
        error = textoFallo(e, 'Sin conexión con el local. El precio no se cambió.')
      }
    } finally {
      guardando = false
    }
  }
</script>

<Hoja titulo="Cambiar precio" {cerrar} apilado={otro !== null || preguntaGrupo}>
  <p class="nota">{ficha.nombre} · hoy {precioVisible({ pesable: ficha.pesable, precio: visto })}</p>
  {#if otro}
    <div class="caja-aviso aten" role="alert">
      <b><Icono nombre="alerta" />{otro.usuario ? `${otro.usuario} lo cambió recién a` : 'Cambió recién a'} {plata(otro.precio)}</b>
    </div>
  {/if}
  {#if preguntaGrupo && ficha.grupo}
    <div class="caja-aviso info" role="alert">
      <b><Icono nombre="alerta" />Cambia en {ficha.grupo.cantidad} productos</b>Comparte precio con otros {ficha.grupo.cantidad - 1} del grupo «{ficha.grupo.nombre}».
    </div>
  {/if}
  <form
    onsubmit={(e) => {
      e.preventDefault()
      if (preguntaGrupo) confirmarGrupo = true
      void guardar()
    }}
  >
    <label class="campo importe">
      <span>Precio nuevo</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="precio" bind:value={texto} /></span>
    </label>
    {#if texto.trim() !== '' && precio === null}
      <p class="fallo" role="alert">No se entiende el importe.</p>
    {:else if ficha.costo !== null && !preguntaGrupo}
      <p class="chica">Costo {plata(ficha.costo)}{valido && precio !== null && ficha.conGanancia ? ` · ${ganancia(precio, ficha.costo)}` : ''}</p>
    {/if}
  </form>
  <!-- Con el aviso del grupo, la lámina no dibuja ni el costo ni los porcentajes. -->
  {#if !preguntaGrupo}
    <div class="chips fila" role="group" aria-label="Subir por porcentaje">
      {#each [5, 10, 15] as pct (pct)}<button type="button" class="chip" disabled={calculando} onclick={() => void subir(pct)}>+{pct} %</button>{/each}
      {#if sugerido !== null}
        <button type="button" class="chip" onclick={() => (texto = centavosAEntrada(sugerido!))}>Sugerido {plata(sugerido)}</button>
      {/if}
    </div>
  {/if}
  <Llave texto={delGrupo ? 'Imprimir las etiquetas' : 'Imprimir la etiqueta ahora'} bind:puesta={imprimir} />
  {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
  {#snippet pie()}
    {#if otro}
      <button type="button" class="btn lleno principal" disabled={!valido || guardando || calculando} onclick={() => void guardar()}>Guardar {valido && precio !== null ? plata(precio) : ''}</button>
      <button type="button" class="btn borde" onclick={cerrar}>Dejar {plata(otro.precio)}</button>
    {:else if preguntaGrupo && ficha.grupo}
      <button
        type="button"
        class="btn lleno principal"
        disabled={!valido || guardando || calculando}
        onclick={() => {
          confirmarGrupo = true
          void guardar()
        }}>Cambiar los {ficha.grupo.cantidad}</button
      >
      <button type="button" class="btn borde" onclick={cerrar}>Cancelar</button>
    {:else}
      <button type="button" class="btn texto" onclick={cerrar}>Cancelar</button>
      <button type="button" class="btn lleno principal" disabled={!valido || guardando || calculando} onclick={() => void guardar()}>Guardar precio</button>
    {/if}
  {/snippet}
</Hoja>
