<script lang="ts">
  // Datos fiscales y certificado de un CUIT (RF-09), con PIN del Dueño (RN-21).
  // La clave se lee del archivo a memoria, nunca se muestra y se descarta al
  // enviar o cerrar (RNF-04). El entorno de ARCA es solo texto. T-PC3-01.
  import { onMount } from 'svelte'
  import type { CuitFiscal, crearClienteFiscal } from '../../lib/fiscalApi'
  import { AVISO_PUNTO_VENTA } from '../../lib/pendientes'
  import { alertaCertificado, etiquetaEntorno, leerPEM, validarFormFiscal } from '../../lib/fiscalVista'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, CLASE_CAMPO, GUARDADO, mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'

  let {
    fiscal,
    cuit,
    entorno,
    recargar,
    pedirPin,
    onCerrar,
    aviso = '',
  }: {
    fiscal: ReturnType<typeof crearClienteFiscal>
    cuit: CuitFiscal
    entorno: string
    recargar: () => Promise<void>
    pedirPin: PedirPin
    onCerrar: () => void
    aviso?: string
  } = $props()

  const TACTIL = 'min-h-12 disabled:cursor-not-allowed disabled:opacity-50!'
  const BOTON = `${CLASE_BOTON} ${TACTIL}`
  const SUAVE = `${CLASE_BOTON_SUAVE} ${TACTIL}`
  const MAX_ARCHIVO = 64 * 1024

  let dialogo: HTMLElement | undefined = $state()
  /* svelte-ignore state_referenced_locally */
  let domicilio = $state(cuit.domicilio)
  /* svelte-ignore state_referenced_locally */
  let inicio = $state(cuit.inicioActividades)
  /* svelte-ignore state_referenced_locally */
  let iibb = $state(cuit.iibb)
  /* svelte-ignore state_referenced_locally */
  let puntoVenta = $state(cuit.puntoVenta === null ? '' : String(cuit.puntoVenta))
  /* svelte-ignore state_referenced_locally */
  let categoria = $state(cuit.categoria)
  let errores = $state<Record<string, string>>({})
  let certPegado = $state('')
  let clavePegada = $state('')
  // Contenido de los archivos: en memoria, sin mostrarse.
  let certArchivo = ''
  let claveArchivo = ''
  let nombreCert = $state('')
  let nombreClave = $state('')
  let estado = $state('')
  let error = $state('')
  let ocupado = $state(false)
  let entornoVisto = $state('')

  const alerta = $derived(alertaCertificado(cuit.certificado))
  const COLOR = { ninguna: '', ambar: 'bg-amber-100 text-amber-900', rojo: 'bg-red-100 text-red-800', gris: 'bg-slate-100 text-slate-700' }

  onMount(() => {
    dialogo?.focus()
    return () => {
      certArchivo = ''
      claveArchivo = ''
    }
  })

  function empezar(): void {
    estado = ''
    error = ''
    errores = {}
  }

  async function elegir(ev: Event, tipo: 'certificado' | 'clave'): Promise<void> {
    const input = ev.currentTarget as HTMLInputElement
    const archivo = input.files?.[0]
    if (!archivo) return
    if (archivo.size > MAX_ARCHIVO) {
      error = 'Ese archivo es demasiado grande.'
      input.value = ''
      return
    }
    error = ''
    const texto = await archivo.text()
    if (tipo === 'certificado') {
      certArchivo = texto
      nombreCert = archivo.name
    } else {
      claveArchivo = texto
      nombreClave = archivo.name
    }
  }

  async function guardarDatos(): Promise<void> {
    if (ocupado) return
    empezar()
    const v = validarFormFiscal({ domicilio, inicioActividades: inicio, iibb, puntoVenta, categoria })
    if (!v.ok) {
      errores = v.errores
      error = Object.values(v.errores).join(' ')
      return
    }
    const d = v.datos
    ocupado = true
    try {
      if (!(await pedirPin((pin) => fiscal.guardarDatos(cuit.cuit, d, pin)))) return
      await recargar()
      estado = GUARDADO
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }

  async function cargarCertificado(): Promise<void> {
    if (ocupado) return
    empezar()
    const cert = leerPEM(certPegado.trim() !== '' ? certPegado : certArchivo, 'certificado')
    if (!cert.ok) {
      error = cert.error
      return
    }
    const clave = leerPEM(clavePegada.trim() !== '' ? clavePegada : claveArchivo, 'clave')
    if (!clave.ok) {
      error = clave.error
      return
    }
    ocupado = true
    try {
      if (!(await pedirPin((pin) => fiscal.cargarCertificado(cuit.cuit, cert.pem, clave.pem, pin)))) return
      certArchivo = ''
      claveArchivo = ''
      certPegado = ''
      clavePegada = ''
      nombreCert = ''
      nombreClave = ''
      await recargar()
      estado = 'Certificado cargado.'
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }

  async function probar(): Promise<void> {
    if (ocupado) return
    empezar()
    ocupado = true
    try {
      const r = await fiscal.probar(cuit.cuit)
      entornoVisto = r.entorno
      estado = `Conexión con ARCA lista. Vence ${new Date(r.vence).toLocaleString('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', dateStyle: 'short', timeStyle: 'short' })}.`
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ocupado) {
      ev.preventDefault()
      onCerrar()
    }
  }
</script>

<div class="fixed inset-0 z-10 flex items-center justify-center overflow-y-auto bg-slate-900/50 p-4" role="presentation">
  <div
    bind:this={dialogo}
    class="max-h-full w-full max-w-2xl overflow-y-auto rounded-xl bg-white p-6 shadow-xl"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-datos-fiscales"
    tabindex="-1"
    onkeydown={alTeclear}
  >
    <div class="flex items-start justify-between gap-3">
      <div>
        <h2 id="titulo-datos-fiscales" class="text-2xl font-bold text-slate-900">Datos fiscales: {cuit.cuit}</h2>
        <p class="text-slate-600">{cuit.razonSocial}</p>
      </div>
      <button type="button" class={SUAVE} onclick={onCerrar}>Cerrar</button>
    </div>

    <p class="mt-3 flex flex-wrap items-center gap-2">
      <span class="rounded-full bg-slate-100 px-3 py-1 text-sm font-medium text-slate-800" data-testid="entorno-arca">{etiquetaEntorno(entornoVisto || entorno)}</span>
      {#if alerta.nivel !== 'ninguna'}
        <span class="rounded-full px-3 py-1 text-sm font-semibold {COLOR[alerta.nivel]}">{alerta.texto}</span>
      {:else if cuit.certificado.huella}
        <span class="text-sm text-slate-600">Certificado vigente</span>
      {/if}
    </p>

    <form class="mt-4 grid grid-cols-2 gap-3" onsubmit={(ev) => { ev.preventDefault(); void guardarDatos() }}>
      <label class="col-span-2 block font-medium text-slate-700">
        Domicilio
        <input class={CLASE_CAMPO} bind:value={domicilio} aria-invalid={errores.domicilio ? 'true' : undefined} />
      </label>
      <label class="block font-medium text-slate-700">
        Inicio de actividades
        <input class={CLASE_CAMPO} placeholder="AAAA-MM-DD" bind:value={inicio} aria-invalid={errores.inicioActividades ? 'true' : undefined} />
      </label>
      <label class="block font-medium text-slate-700">
        Ingresos Brutos
        <input class={CLASE_CAMPO} bind:value={iibb} aria-invalid={errores.iibb ? 'true' : undefined} />
      </label>
      <label class="block font-medium text-slate-700">
        Punto de venta
        <input class={CLASE_CAMPO} inputmode="numeric" bind:value={puntoVenta} aria-invalid={errores.puntoVenta ? 'true' : undefined} />
        <span class="mt-1 block text-sm font-normal text-slate-600" data-testid="aviso-pv-pendiente">{AVISO_PUNTO_VENTA}</span>
      </label>
      <label class="block font-medium text-slate-700">
        Categoría
        <input class={CLASE_CAMPO} maxlength="1" bind:value={categoria} aria-invalid={errores.categoria ? 'true' : undefined} />
      </label>
      <div class="col-span-2">
        <button type="submit" class={BOTON} disabled={ocupado}>Guardar datos</button>
      </div>
    </form>

    <h3 class="mt-6 text-lg font-bold text-slate-900">Certificado de ARCA</h3>
    <p class="text-sm text-slate-600">Elegí el .crt y el .key (la clave sin frase) o pegá su contenido. La clave no se muestra.</p>
    <div class="mt-3 grid grid-cols-2 gap-3">
      <label class="block font-medium text-slate-700">
        Archivo del certificado (.crt)
        <input class={CLASE_CAMPO} type="file" accept=".crt,.pem,.cer" onchange={(ev) => void elegir(ev, 'certificado')} />
        {#if nombreCert}<span class="text-sm text-slate-600">{nombreCert}</span>{/if}
      </label>
      <label class="block font-medium text-slate-700">
        Archivo de la clave (.key)
        <input class={CLASE_CAMPO} type="file" accept=".key,.pem" onchange={(ev) => void elegir(ev, 'clave')} />
        {#if nombreClave}<span class="text-sm text-slate-600">{nombreClave}</span>{/if}
      </label>
      <label class="block font-medium text-slate-700">
        Certificado (PEM)
        <textarea class="{CLASE_CAMPO} h-24 font-mono text-xs" bind:value={certPegado} spellcheck="false"></textarea>
      </label>
      <label class="block font-medium text-slate-700">
        Clave privada (PEM)
        <textarea class="{CLASE_CAMPO} h-24 font-mono text-xs" bind:value={clavePegada} spellcheck="false" autocomplete="off"></textarea>
      </label>
    </div>
    <div class="mt-3 flex flex-wrap gap-3">
      <button type="button" class={BOTON} disabled={ocupado} onclick={() => void cargarCertificado()}>Cargar certificado</button>
      <button type="button" class={SUAVE} disabled={ocupado} onclick={() => void probar()}>Probar conexión con ARCA</button>
    </div>
    <Resultado {estado} error={error || aviso} />
  </div>
</div>
