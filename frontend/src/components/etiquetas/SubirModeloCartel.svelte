<script lang="ts">
  // «Subir un modelo» de cartel (lámina P-Modelo-subir; RF-16, ADR 0078): el archivo se revisa en el servidor ANTES de
  // guardar, se ve con los datos de una oferta y se puede imprimir uno de prueba sin guardar. Los dibujos se muestran
  // como imagen (ADR 0077, D12). El lector se ignora (RN-15, ventana abierta).
  import { validarModeloSVG } from '../../lib/subidaVista'
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import type { Partes } from '../../lib/cartelesApi'
  import { queTraeCartel, rellenoDeCartel } from '../../lib/cartelModelo'
  import { esErrorDeSvg, nombreDeArchivo, partirMensaje } from '../../lib/etiquetaModeloMuestra'
  import { modeloAPng } from '../../lib/etiquetaModeloRaster'
  import type { AnalisisModeloCartel, ClienteModelosCartel } from '../../lib/modelosCartelApi'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../teclado/volver'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Ventana from '../base/Ventana.svelte'
  import VistaModeloCartel from '../carteles/VistaModeloCartel.svelte'
  import TipoModelo from './TipoModelo.svelte'
  import ZonaArchivo from './ZonaArchivo.svelte'

  interface Props {
    modelosApi: ClienteModelosCartel
    /** Una oferta (real o de muestra) con la que ver el modelo. */
    partes: Partes
    /** El archivo que ya estaba elegido al cambiar de tipo. */
    archivoInicial?: File | null
    onArchivo?: (f: File) => void
    onTipo: (t: 'etiqueta' | 'cartel') => void
    onVolver: () => void
    onGuardado: (nombre: string) => void
  }
  let { modelosApi, partes, archivoInicial = null, onArchivo, onTipo, onVolver, onGuardado }: Props = $props()

  const relleno = $derived(rellenoDeCartel(partes))

  let archivo = $state<File | null>(null)
  let svg = $state<string | null>(null)
  let nombre = $state('')
  let analisis = $state<AnalisisModeloCartel | null>(null)
  let errorSvg = $state<{ titulo: string; resto: string } | null>(null)
  let errorNombre = $state<string | null>(null)
  let aviso = $state<{ tono: 'ok' | 'error'; titulo: string; resto: string } | null>(null)
  let validando = $state(false)
  let ocupado = $state(false)

  const nombreLimpio = $derived(nombre.trim())
  const puedeGuardar = $derived(analisis !== null && svg !== null && nombreLimpio !== '' && !ocupado && !validando)
  const puedeProbar = $derived(analisis !== null && svg !== null && !ocupado && !validando)

  function avisoDe(tono: 'ok' | 'error', m: string): { tono: 'ok' | 'error'; titulo: string; resto: string } {
    const p = partirMensaje(m)
    return { tono, titulo: p.titulo, resto: p.resto }
  }

  async function validar(): Promise<void> {
    const s = svg
    if (s === null) return
    validando = true
    errorSvg = null
    analisis = null
    aviso = null
    try {
      analisis = await modelosApi.validar(s)
    } catch (e) {
      if (e instanceof ErrorApi && esErrorDeSvg(e.codigo)) errorSvg = partirMensaje(e.message)
      else aviso = avisoDe('error', 'No se pudo revisar el modelo. Probá de nuevo.')
    } finally {
      validando = false
    }
  }

  async function elegirArchivo(f: File): Promise<void> {
    archivo = f
    onArchivo?.(f)
    const falla = validarModeloSVG(f)
    if (falla !== null) {
      svg = null
      analisis = null
      aviso = null
      errorSvg = partirMensaje(falla)
      return
    }
    try {
      svg = await f.text()
    } catch {
      svg = null
      aviso = avisoDe('error', 'No se pudo leer el archivo. Probá de nuevo.')
      return
    }
    if (nombre.trim() === '') nombre = nombreDeArchivo(f.name)
    errorNombre = null
    await validar()
  }

  async function guardar(): Promise<void> {
    const s = svg
    if (!puedeGuardar || s === null) return
    ocupado = true
    errorNombre = null
    aviso = null
    try {
      const r = await modelosApi.subir(nombreLimpio, s)
      onGuardado(r.modelo.nombre)
    } catch (e) {
      if (e instanceof ErrorApi && (e.codigo === 'modelo_repetido' || e.codigo === 'datos_invalidos')) errorNombre = e.message
      else if (e instanceof ErrorApi && esErrorDeSvg(e.codigo)) {
        errorSvg = partirMensaje(e.message)
        analisis = null
      } else aviso = avisoDe('error', e instanceof ErrorApi ? e.message : MENSAJE_GENERICO)
    } finally {
      ocupado = false
    }
  }

  /** Imprime de prueba el archivo que se está subiendo, sin guardarlo. */
  async function probar(): Promise<void> {
    const s = svg
    const alto = analisis?.alto_px
    if (ocupado || s === null || alto === undefined) return
    ocupado = true
    aviso = null
    try {
      const r = await modelosApi.probarSinGuardar(s, await modeloAPng(s, alto, relleno))
      aviso = r.impresa ? { tono: 'ok', titulo: 'Salió el cartel de prueba.', resto: '' } : avisoDe('error', r.mensaje ?? 'La impresora no responde. La prueba no se imprimió.')
    } catch (e) {
      if (e instanceof ErrorApi && esErrorDeSvg(e.codigo)) errorSvg = partirMensaje(e.message)
      else aviso = avisoDe('error', e instanceof ErrorApi ? e.message : 'No se pudo armar el cartel de prueba.')
    } finally {
      ocupado = false
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat || !esTeclaVolver(ev)) return
    usarTecla(ev)
    if (!ocupado) onVolver()
  }

  onMount(() => {
    if (archivoInicial !== null) void elegirArchivo(archivoInicial)
  })
</script>

<svelte:window onkeydown={alTeclear} />

<Ventana titulo="Subir un modelo" tamano="max-w-185" testid="modal-modelos-cartel" testidCerrar="modelos-cartel-cerrar" escCierra={false} claseCuerpo="flex gap-4 overflow-y-auto px-4 py-3.5" onCerrar={() => (ocupado ? undefined : onVolver())}>
  <div class="flex min-w-0 flex-1 flex-col gap-2.5">
    <TipoModelo tipo="cartel" {onTipo} deshabilitado={ocupado} />
    <Campo rotulo="Nombre" value={nombre} oninput={(ev) => { nombre = ev.currentTarget.value; errorNombre = null }} maxlength={60} placeholder="Por ejemplo: Oferta de la semana" error={errorNombre} />
    {#if errorNombre}<span class="sr-only" data-testid="modelo-cartel-error-nombre">{errorNombre}</span>{/if}
    <ZonaArchivo {archivo} testidEntrada="modelo-cartel-archivo" testidElegir="modelo-cartel-elegir" testidNombre="modelo-cartel-nombre-archivo" etiquetaEntrada="Archivo del modelo de cartel" onArchivo={(f) => void elegirArchivo(f)} />
    {#if errorSvg}
      <Aviso tipo="error" rol="alert" testid="modelo-cartel-error" titulo={errorSvg.titulo} texto={errorSvg.resto} />
    {:else if analisis}
      <Aviso tipo="listo" titulo="El archivo pasó la revisión." texto="Se puede guardar." />
      <p class="m-0 text-detalle text-tinta-suave" data-testid="modelo-cartel-que-trae">Trae: {queTraeCartel(analisis.marcas, analisis.tiene_codigo_barras).join(' · ')}</p>
      {#each analisis.avisos as a (a)}<p class="m-0 text-detalle text-atencion">{a}</p>{/each}
    {:else if validando}
      <p class="m-0 text-tinta-suave">Revisando el modelo…</p>
    {:else}
      <p class="m-0 text-detalle text-tinta-suave">
        El cartel se arma afuera y se sube acá. Tiene que decir <b>{'{{precio}}'}</b> donde va el precio. También puede llevar {'{{nombre}}'}, {'{{precio_antes}}'}, {'{{ahorro}}'}, {'{{porcentaje}}'}, {'{{vigencia}}'}, {'{{precio_kilo}}'}, {'{{precio_litro}}'} y el recuadro codigo_barras.
      </p>
    {/if}
    {#if aviso}
      <Aviso tipo={aviso.tono === 'ok' ? 'listo' : 'atencion'} rol={aviso.tono === 'ok' ? 'status' : 'alert'} testid="aviso-modelos-cartel" titulo={aviso.titulo} texto={aviso.resto} />
    {/if}
  </div>
  <div class="flex w-72.5 shrink-0 flex-col gap-2">
    <div class="text-minimo font-semibold text-tinta-suave">Así sale con una oferta de verdad</div>
    <div class="flex justify-center rounded-control border border-linea bg-fondo p-4">
      {#if analisis !== null && svg !== null}
        <div class="w-57.5 max-w-full"><VistaModeloCartel {svg} alto={analisis.alto_px} {relleno} testid="modelo-cartel-vista" /></div>
      {:else}
        <p class="m-0 py-8 text-center text-tinta-suave" data-testid="modelo-cartel-sin-vista">Elegí un archivo para ver cómo sale.</p>
      {/if}
    </div>
    {#if analisis !== null}<span class="truncate text-detalle text-tinta-suave">Con <b>{partes.titulo}</b></span>{/if}
    <Boton tamano="encabezado" icono="impresora" class="self-start" data-testid="modelo-cartel-probar-nuevo" disabled={!puedeProbar} onclick={() => void probar()}>Imprimir una de prueba</Boton>
  </div>
  {#snippet pie()}
    <Boton disabled={ocupado} onclick={onVolver}>Volver</Boton>
    <Boton variante="principal" icono="listo" data-primario data-testid="modelo-cartel-guardar" disabled={!puedeGuardar} onclick={() => void guardar()}>Guardar el modelo</Boton>
  {/snippet}
</Ventana>
