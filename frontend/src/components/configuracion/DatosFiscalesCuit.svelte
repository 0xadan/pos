<script lang="ts">
  // Datos fiscales y certificado de un CUIT (RF-09), con PIN del Dueño (RN-21).
  // La clave se lee del archivo a memoria, nunca se muestra y se descarta al
  // enviar o cerrar (RNF-04). El entorno de ARCA es solo texto. T-PC3-01.
  // T-DIS-06: boceto ModalDatosFiscales (980×580, dos tarjetas con su botón arriba, sin pie; ✕ en lugar de «Cerrar»).
  import { onMount } from 'svelte'
  import type { CuitFiscal, crearClienteFiscal } from '../../lib/fiscalApi'
  import { AVISO_PUNTO_VENTA } from '../../lib/pendientes'
  import { insigniaCertificado } from '../../lib/configuracionVista'
  import { etiquetaEntorno, leerPEM, validarFormFiscal } from '../../lib/fiscalVista'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { CLASE_BOTON, GUARDADO, mensajeDe, type PedirPin } from './comun'
  import { recuperarFoco, teclaModal } from './foco'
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

  const MAX_ARCHIVO = 64 * 1024

  let dialogo: HTMLDivElement | undefined = $state()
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

  const insignia = $derived(insigniaCertificado(cuit.certificado))

  onMount(() => {
    dialogo?.focus()
    return olvidarSecretos
  })

  // RNF-04 (revisión F4): certificado y clave no quedan en memoria ni en los campos después de intentar
  // cargarlos (bien, mal o con el PIN cancelado) ni al cerrar el modal.
  function olvidarSecretos(): void {
    certArchivo = ''
    claveArchivo = ''
    certPegado = ''
    clavePegada = ''
    nombreCert = ''
    nombreClave = ''
    for (const i of dialogo?.querySelectorAll<HTMLInputElement>('input[type="file"]') ?? []) i.value = ''
  }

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
      void recuperarFoco(dialogo)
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
      const hecho = await pedirPin((pin) => fiscal.cargarCertificado(cuit.cuit, cert.pem, clave.pem, pin))
      olvidarSecretos()
      if (!hecho) return
      await recargar()
      estado = 'Certificado cargado.'
    } catch (e) {
      olvidarSecretos()
      error = mensajeDe(e)
    } finally {
      ocupado = false
      void recuperarFoco(dialogo)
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
      void recuperarFoco(dialogo)
    }
  }

</script>

{#snippet archivo(id: string, rotulo: string, aria: string, texto: string, nombre: string, accept: string, tipo: 'certificado' | 'clave')}
  <div class="flex min-w-0 flex-col">
    <span class="etiqueta-campo">{rotulo}</span>
    <label
      for={id}
      class="flex h-[3.2em] cursor-pointer items-center gap-[0.5333em] rounded-[0.6667em] border border-dashed border-borde-fuerte bg-superficie px-[0.9333em] text-[0.9375em] font-semibold whitespace-nowrap text-tinta-suave focus-within:border-foco focus-within:shadow-[0_0_0_4px_var(--color-foco-halo)] hover:bg-fondo"
    >
      <svg class="size-[1.2em] flex-none" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
        ><path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9z"></path><path d="M14 3v6h6"></path></svg
      >
      <span class="min-w-0 truncate">{nombre || texto}</span>
      <input {id} class="sr-only" type="file" {accept} aria-label={aria} onchange={(ev) => void elegir(ev, tipo)} />
    </label>
  </div>
{/snippet}

<MarcoModal
  titulo="Datos fiscales: {cuit.cuit}"
  onCerrar={() => (ocupado ? undefined : onCerrar())}
  bind:dialogo
  tamano="h-[36.25em] max-w-[61.25em]"
  ariaCerrar="Cerrar"
  cerrarDeshabilitado={ocupado}
  onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, ocupado)}
>
  <div class="flex shrink-0 flex-wrap items-center gap-[0.5em]">
    <span class="mr-auto font-semibold">{cuit.razonSocial}</span>
    <Insignia tono="neutra" texto={etiquetaEntorno(entornoVisto || entorno)} testid="entorno-arca" />
    {#if insignia}
      <Insignia tono={insignia.tono} texto={insignia.texto} />
    {:else if cuit.certificado.huella}
      <Insignia tono="exito" texto="✓ Certificado vigente" />
    {/if}
  </div>
  <Resultado {estado} error={error || aviso} />
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <form
      class="flex min-w-0 flex-1 flex-col gap-[0.75em] rounded-[0.75em] border border-borde bg-suave px-[1.125em] py-[1em]"
      aria-labelledby="titulo-datos-factura"
      onsubmit={(ev) => {
        ev.preventDefault()
        void guardarDatos()
      }}
    >
      <div class="flex items-center justify-between gap-[0.75em]">
        <h3 id="titulo-datos-factura" class="m-0 text-[1.125em] font-bold">Datos para la factura</h3>
        <button type="submit" class={CLASE_BOTON} disabled={ocupado}>Guardar datos · PIN</button>
      </div>
      <CampoGestion etiqueta="Domicilio" para="fiscal-domicilio" error={errores.domicilio}>
        <input id="fiscal-domicilio" class="campo-gestion h-[2.8235em]" bind:value={domicilio} aria-invalid={errores.domicilio ? 'true' : undefined} />
      </CampoGestion>
      <div class="grid grid-cols-2 gap-x-[0.875em] gap-y-[0.75em]">
        <CampoGestion etiqueta="Inicio de actividades" para="fiscal-inicio" error={errores.inicioActividades}>
          <input id="fiscal-inicio" class="campo-gestion h-[2.8235em]" placeholder="AAAA-MM-DD" bind:value={inicio} aria-invalid={errores.inicioActividades ? 'true' : undefined} />
        </CampoGestion>
        <CampoGestion etiqueta="Ingresos Brutos" para="fiscal-iibb" error={errores.iibb}>
          <input id="fiscal-iibb" class="campo-gestion h-[2.8235em]" bind:value={iibb} aria-invalid={errores.iibb ? 'true' : undefined} />
        </CampoGestion>
        <CampoGestion etiqueta="Punto de venta" para="fiscal-pv" error={errores.puntoVenta}>
          <input id="fiscal-pv" class="campo-gestion h-[2.8235em]" inputmode="numeric" bind:value={puntoVenta} aria-invalid={errores.puntoVenta ? 'true' : undefined} />
        </CampoGestion>
        <CampoGestion etiqueta="Categoría" para="fiscal-categoria" error={errores.categoria}>
          <input id="fiscal-categoria" class="campo-gestion h-[2.8235em]" maxlength="1" bind:value={categoria} aria-invalid={errores.categoria ? 'true' : undefined} />
        </CampoGestion>
      </div>
      <p class="m-0 text-[0.875em] text-tinta-2" data-testid="aviso-pv-pendiente">{AVISO_PUNTO_VENTA}</p>
    </form>
    <div class="flex min-w-0 flex-1 flex-col gap-[0.75em] rounded-[0.75em] border border-borde bg-suave px-[1.125em] py-[1em]" role="group" aria-labelledby="titulo-certificado">
      <div class="flex items-center justify-between gap-[0.75em]">
        <h3 id="titulo-certificado" class="m-0 text-[1.125em] font-bold">Certificado de ARCA</h3>
        <button type="button" class={CLASE_BOTON} disabled={ocupado} onclick={() => void cargarCertificado()}>Cargar certificado · PIN</button>
      </div>
      <p class="m-0 text-[0.875em] text-tinta-2">Elegí el .crt y el .key (la clave sin frase) o pegá su contenido. La clave no se muestra.</p>
      <div class="grid grid-cols-2 items-start gap-[0.75em]">
        {@render archivo('fiscal-crt', 'Archivo del certificado', 'Archivo del certificado (.crt)', 'Elegir .crt', nombreCert, '.crt,.pem,.cer', 'certificado')}
        {@render archivo('fiscal-key', 'Archivo de la clave', 'Archivo de la clave (.key)', 'Elegir .key', nombreClave, '.key,.pem', 'clave')}
        <CampoGestion etiqueta="Certificado (PEM)" para="fiscal-cert-pem">
          <textarea id="fiscal-cert-pem" class="campo-gestion h-[5.9286em] resize-none px-[1em] py-[0.8571em] font-mono text-[0.875em] placeholder:font-caja" placeholder="o pegalo acá" bind:value={certPegado} spellcheck="false"
          ></textarea>
        </CampoGestion>
        <CampoGestion etiqueta="Clave privada (PEM)" para="fiscal-clave-pem">
          <textarea
            id="fiscal-clave-pem"
            class="campo-gestion h-[5.9286em] resize-none px-[1em] py-[0.8571em] font-mono text-[0.875em] placeholder:font-caja"
            placeholder="o pegala acá"
            bind:value={clavePegada}
            spellcheck="false"
            autocomplete="off"
          ></textarea>
        </CampoGestion>
      </div>
      <div class="flex justify-end">
        <button type="button" class="boton-gestion h-[3.2em]" disabled={ocupado} onclick={() => void probar()}>Probar conexión con ARCA</button>
      </div>
    </div>
  </div>
</MarcoModal>
