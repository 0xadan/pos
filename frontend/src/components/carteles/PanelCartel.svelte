<script lang="ts">
  // «Cómo sale» de la pestaña Carteles (lámina P-Carteles; RF-16, ADR 0068, propuesta 0068): «Dónde va», modelo, «En la
  // hoja A4», vista previa del renglón elegido, «Guardar como PDF» e «Imprimir N carteles». Sirve para uno o varios:
  // el modelo elegido vale para las ofertas a las que les sirve y a las demás les toca el último que se usó para su
  // tipo. La Epson imprime imagen de 1 bit por la cola (una llamada por oferta, con sus copias); la Vidriera sale como
  // PDF A4. Todo va por la API: se dibujan las `Partes` que dice el backend y se manda la `version` que se usó.
  import { onMount, tick, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import type { ClienteCarteles, ImagenPdf, Partes } from '../../lib/cartelesApi'
  import { abrirVentanaPdf, descargarPdf, medidasDeSvg, mostrarPdf, svgAPng } from '../../lib/cartelesImprimir'
  import { instalarLetrasPagina } from '../../lib/cartelesLetras'
  import { cargaConError, cartelesDelLote, clasificarErrorImprimir, MENSAJE_EN_COLA, mensajeLoteParcial, PIE_VACIO, textoImprimirLote, type PieCartelEstado } from '../../lib/cartelesModal'
  import {
    admiteSubidos,
    esEpson,
    galeria,
    guardarUltimoModelo,
    MEDIOS,
    mediosDisponibles,
    modeloInicial,
    modelosDe,
    opcionesDestacar,
    orientacionEfectiva,
    orientacionFija,
    porHojaPosibles,
    tamanoDestino,
    type Destacar,
    type Medio,
    type Orientacion,
    type PorHoja,
  } from '../../lib/cartelesModelos'
  import { idSubido, rellenoDeCartel, subidoDe, vanEnMedio } from '../../lib/cartelModelo'
  import { modeloAPng } from '../../lib/etiquetaModeloRaster'
  import type { ModeloCartelConSvg } from '../../lib/modelosCartelApi'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import PieCartel from './PieCartel.svelte'
  import VistaModeloCartel from './VistaModeloCartel.svelte'
  import VistaMolde from './VistaMolde.svelte'

  interface Props {
    api: ClienteCarteles
    /** Las ofertas tildadas, en el orden de la lista. */
    ids: number[]
    /** El renglón que se mira. */
    vistaId: number | null
    /** Copias por oferta (sin dato, 1). */
    copias?: Readonly<Record<number, number>>
    /** Modelos de cartel del Dueño, con su SVG. */
    subidos?: ModeloCartelConSvg[]
    /** Vuelve a leer los modelos subidos (uno se dio de baja). */
    recargarSubidos?: () => Promise<void>
    /** Después de imprimir (puede haber quedado un cartel en la cola). */
    alImprimir?: () => void
    /** F-035: el lote se cortó y estas ofertas ya salieron (el que tilda las saca). */
    alSalir?: (ofertaIds: number[]) => void
    /** Para pruebas: arranca con estas `Partes` en vez de pedirlas. */
    cargaInicial?: Partes[]
    /** Para pruebas: arranca con este error de carga. */
    errorInicial?: { mensaje: string; reintentar: boolean }
  }
  let { api, ids, vistaId, copias = {}, subidos = [], recargarSubidos, alImprimir, alSalir, cargaInicial, errorInicial }: Props = $props()

  const HOJAS: Record<PorHoja, string> = { 1: 'Hoja entera', 2: 'De a 2 por hoja', 4: 'De a 4 por hoja' }
  const NOMBRE_MEDIO: Record<Medio, string> = { gondola: 'Góndola', mostrador: 'Mostrador', estante: 'Estante', vidriera: 'Vidriera A4' }

  // svelte-ignore state_referenced_locally
  let porId = $state<Record<number, Partes>>(Object.fromEntries((cargaInicial ?? []).map((p) => [p.oferta_id, p])))
  let cargando = $state(false)
  // svelte-ignore state_referenced_locally
  let errorCarga = $state<{ mensaje: string; reintentar: boolean } | null>(errorInicial ?? null)
  let medioElegido = $state<Medio>('mostrador')
  let elegido = $state<string | null>(null)
  let porHoja = $state<PorHoja>(1)
  let orientacion = $state<Orientacion>('vertical')
  let destacar = $state<Destacar>('precio')
  let pie = $state<PieCartelEstado>(PIE_VACIO)
  let ocupado = $state(false)
  let apagado = $state(false)
  let oculto = $state<HTMLDivElement>()
  let actual = $state<{ partes: Partes; modelo: string } | null>(null)

  /** Las ofertas que hacen falta: las tildadas y la que se mira. */
  const necesarias = $derived([...new Set([...ids, ...(vistaId === null ? [] : [vistaId])])])
  const clave = $derived(necesarias.join(','))
  const cargadas = $derived(necesarias.map((id) => porId[id]).filter((p): p is Partes => p !== undefined))
  const vista = $derived((vistaId === null ? undefined : porId[vistaId]) ?? cargadas[0])
  const listo = $derived(!errorCarga && necesarias.length > 0 && cargadas.length === necesarias.length)
  const disponibles = $derived(MEDIOS.map((m) => m.id).filter((m) => cargadas.some((p) => mediosDisponibles(p).includes(m))))
  const idsSubidos = $derived(subidos.map((m) => m.id))
  /** Si el elegido no sirve para nada de lo cargado, va Mostrador o el primero que sirva. */
  const medio = $derived<Medio>(
    disponibles.length === 0 || disponibles.includes(medioElegido) ? medioElegido : disponibles.includes('mostrador') ? 'mostrador' : disponibles[0],
  )

  /** El modelo de una oferta: el elegido si le sirve; si no, el que corresponde a su tipo. */
  function modeloPara(p: Partes): string | null {
    if (elegido !== null) {
      const n = subidoDe(elegido)
      if (n !== null) {
        if (admiteSubidos(p) && vanEnMedio(medio) && modelosDe(p, medio).length > 0 && idsSubidos.includes(n)) return elegido
      } else if (modelosDe(p, medio).includes(elegido)) return elegido
    }
    return modeloInicial(p, medio, undefined, idsSubidos)
  }
  const subidoPara = (p: Partes): ModeloCartelConSvg | null => {
    const n = subidoDe(modeloPara(p))
    return n === null || !esEpson(medio) ? null : (subidos.find((m) => m.id === n) ?? null)
  }

  const modeloVista = $derived(vista === undefined ? null : modeloPara(vista))
  const subidoVista = $derived(vista === undefined ? null : subidoPara(vista))
  const opciones = $derived(
    vista === undefined
      ? []
      : [...galeria(vista, medio), ...(admiteSubidos(vista) && vanEnMedio(medio) && modelosDe(vista, medio).length > 0 ? subidos.map((m) => ({ id: idSubido(m.id), nombre: m.nombre })) : [])],
  )

  const tildadas = $derived(ids.map((id) => porId[id]).filter((p): p is Partes => p !== undefined))
  /** Las que salen en este medio (con una sola, el backend decide si todavía se puede). */
  const salen = $derived(
    ids.length === 1 ? tildadas.filter((p) => modelosDe(p, medio).length > 0) : cartelesDelLote(tildadas, medio).salen,
  )
  /** Las tildadas que no salen en este medio, con nombre: si no, hay que adivinar cuál es. */
  const salteadas = $derived(tildadas.filter((p) => !salen.includes(p)).map((p) => p.titulo))
  const textoSalteadas = $derived(
    `No ${salteadas.length === 1 ? 'sale' : 'salen'} en este cartel: ${salteadas.slice(0, 2).join(', ')}${salteadas.length > 2 ? ` y ${salteadas.length - 2} más` : ''}.`,
  )
  const total = $derived(salen.reduce((n, p) => n + (copias[p.oferta_id] ?? 1), 0))
  const vidriera = $derived(medio === 'vidriera')
  const habilitado = $derived(listo && salen.length > 0 && !ocupado && !apagado)
  const orientacionActual = $derived(orientacionEfectiva(orientacion, modeloVista ?? '', porHoja))
  const fija = $derived(orientacionFija(modeloVista ?? '', porHoja))

  let cargaVuelta = 0
  async function cargar(pedidas: number[] = necesarias): Promise<void> {
    const mia = ++cargaVuelta
    if (pedidas.length === 0) return
    cargando = true
    errorCarga = null
    try {
      const lista = pedidas.length === 1 ? [await api.partes(pedidas[0])] : (await api.lote(pedidas)).carteles
      if (mia !== cargaVuelta) return
      porId = { ...porId, ...Object.fromEntries(lista.map((p) => [p.oferta_id, p])) }
    } catch (e) {
      if (mia !== cargaVuelta) return
      const c = cargaConError(e)
      errorCarga = c.estado === 'error' ? c : { mensaje: 'Algo falló. Probá de nuevo.', reintentar: true }
    } finally {
      if (mia === cargaVuelta) cargando = false
    }
  }

  // Al cambiar lo tildado o el renglón mirado se piden las partes que falten; el aviso de abajo se limpia.
  let claveAntes: string | null = null
  let idsAntes = ''
  $effect(() => {
    const k = clave
    const t = ids.join(',')
    untrack(() => {
      if (t !== idsAntes) {
        idsAntes = t
        pie = PIE_VACIO
        apagado = false
      }
      if (k === claveAntes) return
      const primera = claveAntes === null
      claveAntes = k
      errorCarga = null
      if (primera && cargaInicial !== undefined) return
      if (necesarias.length === 1 || necesarias.some((id) => porId[id] === undefined)) void cargar(necesarias)
    })
  })

  onMount(() => {
    void instalarLetrasPagina().catch(() => undefined)
  })

  /** Pone el cartel fuera de pantalla y lo pasa a imagen. */
  async function imagenDe(p: Partes, modelo: string): Promise<{ png: Blob; error: string | null }> {
    actual = { partes: p, modelo }
    await tick()
    const svg = oculto?.querySelector('svg')
    if (!svg) throw new Error('No se dibujó el cartel.')
    const t = esEpson(medio)
      ? tamanoDestino({ tipo: 'epson', ...medidasDeSvg(svg) })
      : tamanoDestino({ tipo: 'a4', porHoja, orientacion: orientacionEfectiva(orientacion, modelo, porHoja) })
    if (t.error !== null) return { png: new Blob(), error: t.error }
    return { png: await svgAPng(svg, t), error: null }
  }

  async function imprimir(modo: 'imprimir' | 'guardar'): Promise<void> {
    if (!habilitado) return
    const lista = salen.map((p) => ({ partes: p, modelo: modeloPara(p) ?? '', subido: subidoPara(p), copias: copias[p.oferta_id] ?? 1 }))
    // En la Vidriera la ventana se abre ya, dentro del clic: después de un `await` el navegador la bloquea.
    const ventana = vidriera && modo === 'imprimir' ? abrirVentanaPdf() : null
    ocupado = true
    pie = PIE_VACIO
    let enCola = 0
    let salieron = 0
    const salidos: number[] = []
    // F-035: lo que ya salió queda destildado, para que «Imprimir» no lo repita. El aviso del corte se conserva.
    const destildarSalidos = (): void => {
      if (salidos.length === 0) return
      alSalir?.(salidos)
      idsAntes = ids.join(',')
    }
    try {
      if (esEpson(medio)) {
        for (const { partes, modelo, subido, copias: n } of lista) {
          let png: Blob
          if (subido !== null) {
            png = new Blob([new Uint8Array(await modeloAPng(subido.svg, subido.alto_px, rellenoDeCartel(partes)))], { type: 'image/png' })
          } else {
            const r = await imagenDe(partes, modelo)
            if (r.error !== null) {
              pie = { tipo: 'error', mensaje: mensajeLoteParcial(salieron, lista.length, r.error) }
              destildarSalidos()
              return
            }
            png = r.png
          }
          const c = await api.imprimir(png, { copias: n, ofertaId: partes.oferta_id, version: partes.version, ...(subido === null ? {} : { modeloId: subido.id }) })
          salieron++
          salidos.push(partes.oferta_id)
          if (c.estado !== 'IMPRESA') enCola++
          if (subido === null) guardarUltimoModelo(medio, partes.tipo, modelo)
        }
        pie = enCola === 0 ? { tipo: 'impreso' } : { tipo: 'en_cola', mensaje: MENSAJE_EN_COLA }
        alImprimir?.()
      } else {
        // Con un solo cartel la copia llena la hoja (2 o 4 iguales); con varios se reparten.
        const porCopia = lista.length === 1 ? porHoja : 1
        const cuantas = lista.reduce((n, x) => n + x.copias * porCopia, 0)
        if (cuantas > 20) {
          pie = { tipo: 'error', mensaje: 'La hoja A4 admite hasta 20 carteles por vez. Bajá las copias.' }
          ventana?.close()
          return
        }
        const imagenes: ImagenPdf[] = []
        for (const { partes, modelo, copias: n } of lista) {
          const r = await imagenDe(partes, modelo)
          if (r.error !== null) {
            pie = { tipo: 'error', mensaje: r.error }
            ventana?.close()
            return
          }
          imagenes.push(...Array.from({ length: n * porCopia }, () => ({ png: r.png, ofertaId: partes.oferta_id, version: partes.version })))
        }
        const pdf = await api.pdf(porHoja, imagenes)
        if (modo === 'guardar') descargarPdf(pdf)
        else mostrarPdf(ventana, pdf)
        for (const { partes, modelo } of lista) guardarUltimoModelo(medio, partes.tipo, modelo)
      }
    } catch (e) {
      ventana?.close()
      // El modelo subido se eliminó (o ya no está): se avisa, se vuelve a leer la lista e «Imprimir» sigue prendido.
      if (lista.some((x) => x.subido !== null) && e instanceof ErrorApi && (e.codigo === 'modelo_de_baja' || e.codigo === 'no_existe')) {
        pie = { tipo: 'error', mensaje: e.message }
        destildarSalidos()
        await recargarSubidos?.()
        return
      }
      const r = clasificarErrorImprimir(e)
      pie = { tipo: 'error', mensaje: mensajeLoteParcial(salieron, lista.length, r.mensaje) }
      if (r.apagaImprimir) apagado = true
      destildarSalidos()
      // La oferta cambió: se piden las partes de nuevo y se redibuja lo que se ve.
      if (r.rearmar) await cargar(necesarias)
      if (salieron > 0) alImprimir?.()
    } finally {
      actual = null
      ocupado = false
    }
  }
</script>

{#if errorCarga}
  <Aviso
    tipo="error"
    rol="alert"
    testid="cartel-carga-error"
    titulo={errorCarga.mensaje}
    accion={errorCarga.reintentar ? { texto: 'Reintentar', onclick: () => void cargar(necesarias), testid: 'cartel-reintentar' } : undefined}
  />
{/if}

<div class="flex shrink-0 flex-col gap-0.75">
  <span class="text-minimo font-semibold text-tinta-suave">Dónde va</span>
  <FilaBotones
    etiqueta="Dónde va"
    testid="cartel-medio"
    estirar
    class="[&>button]:h-8 [&>button]:px-1"
    deshabilitado={ocupado}
    opciones={MEDIOS.map((m) => ({ id: m.id, nombre: NOMBRE_MEDIO[m.id], deshabilitado: cargadas.length > 0 ? !disponibles.includes(m.id) : necesarias.length === 0 || errorCarga !== null }))}
    elegido={cargadas.length > 0 ? medio : null}
    onElegir={(m) => {
      medioElegido = m
      elegido = null
    }}
  />
</div>

<div class="flex shrink-0 items-end gap-2">
  <ListaElegir rotulo="Modelo" class="flex-1" value={modeloVista ?? ''} disabled={ocupado || opciones.length === 0} data-testid="cartel-modelo" onchange={(v) => (elegido = v)}>
    {#each opciones as o (o.id)}<option value={o.id}>{o.nombre}</option>{/each}
  </ListaElegir>
  <ListaElegir rotulo="En la hoja A4" class="flex-1" value={String(porHoja)} disabled={ocupado || !vidriera} data-testid="cartel-por-hoja" onchange={(v) => (porHoja = Number(v) as PorHoja)}>
    {#each porHojaPosibles() as n (n)}<option value={String(n)}>{HOJAS[n]}</option>{/each}
  </ListaElegir>
</div>

{#if vidriera && vista !== undefined}
  <div class="flex shrink-0 flex-wrap items-center gap-x-3 gap-y-1">
    <FilaBotones
      etiqueta="Orientación"
      testid="cartel-orientacion"
      variante="pildoras"
      deshabilitado={ocupado}
      opciones={[
        { id: 'vertical', nombre: 'Vertical', deshabilitado: fija !== null && orientacionActual !== 'vertical' },
        { id: 'horizontal', nombre: 'Horizontal', deshabilitado: fija !== null && orientacionActual !== 'horizontal' },
      ]}
      elegido={orientacionActual}
      onElegir={(o) => {
        if (fija === null) orientacion = o as Orientacion
      }}
    />
    <!-- Por categoría o por monto no hay precio ni ahorro para destacar. -->
    {#if vista.tipo !== 'CATEGORIA' && vista.tipo !== 'MONTO'}
      <FilaBotones etiqueta="Destacar" testid="cartel-destacar" variante="pildoras" deshabilitado={ocupado} opciones={opcionesDestacar(vista)} elegido={destacar} onElegir={(d) => (destacar = d)} />
    {/if}
  </div>
{/if}

<div class="flex min-h-48 flex-1 justify-center rounded-control border border-linea bg-fondo p-5" data-testid="cartel-vista">
  {#if vista !== undefined && modeloVista !== null}
    {#if subidoVista !== null}
      <div class="h-full w-56 max-w-full overflow-auto" data-testid="cartel-molde">
        <VistaModeloCartel svg={subidoVista.svg} alto={subidoVista.alto_px} relleno={rellenoDeCartel(vista)} alt={`Cartel ${subidoVista.nombre}`} testid="cartel-vista-subido" />
      </div>
    {:else}
      <div class="flex h-full w-full min-w-0 justify-center [&>svg]:h-full [&>svg]:w-auto [&>svg]:max-w-full [&>svg]:bg-white" data-testid="cartel-molde">
        <VistaMolde partes={vista} {medio} modelo={modeloVista} porHoja={vidriera ? porHoja : 1} {orientacion} {destacar} />
      </div>
    {/if}
  {:else}
    <span class="self-center text-center text-tinta-suave" data-testid={cargando ? 'cartel-cargando' : 'carteles-sin-elegir'}>{cargando ? 'Cargando…' : necesarias.length === 0 ? 'Elegí una oferta para ver su cartel.' : ''}</span>
  {/if}
</div>

{#if salteadas.length > 0 && listo}
  <p class="m-0 text-detalle text-tinta-suave" data-testid="cartel-lote-salteadas">{textoSalteadas}</p>
{/if}

<PieCartel {pie} />

<div bind:this={oculto} aria-hidden="true" class="pointer-events-none fixed top-0 -left-[9999px] [&>svg]:h-auto [&>svg]:w-80">
  {#if actual !== null}
    <VistaMolde partes={actual.partes} {medio} modelo={actual.modelo} porHoja={vidriera ? porHoja : 1} {orientacion} {destacar} />
  {/if}
</div>

{#if !vidriera}
  <p class="m-0 shrink-0 text-detalle text-tinta-suave" data-testid="cartel-pdf-motivo">El PDF es para la hoja de la vidriera (A4).</p>
{/if}

<div class="flex shrink-0 items-end gap-2">
  <Boton tamano="codigo" data-testid="cartel-guardar-pdf" disabled={!habilitado || !vidriera} title={vidriera ? undefined : 'El PDF es para la hoja de la vidriera (A4).'} onclick={() => void imprimir('guardar')}>Guardar como PDF</Boton>
  <Boton variante="principal" tamano="codigo" icono="impresora" class="min-w-0 flex-1" data-testid="cartel-imprimir" disabled={!habilitado} onclick={() => void imprimir('imprimir')}>{textoImprimirLote(total)}</Boton>
</div>
