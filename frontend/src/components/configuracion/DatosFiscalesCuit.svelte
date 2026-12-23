<script lang="ts">
  // Certificado nuevo de un CUIT (RF-09), con PIN del Dueño (RN-21): lienzo 00f4 (ConfDatosFiscales). Los datos para la
  // factura y la prueba de la conexión viven ahora en la ficha del CUIT. La clave se lee del archivo a memoria, nunca se
  // muestra y se descarta al enviar o cerrar (RNF-04). T-PC3-01.
  import Candado from './Candado.svelte'
  import { onMount } from 'svelte'
  import type { CuitFiscal, crearClienteFiscal } from '../../lib/fiscalApi'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import { leerPEM } from '../../lib/fiscalVista'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { mensajeDe, type PedirPin } from './comun'
  import { recuperarFoco, teclaModal } from './foco'
  import Resultado from './Resultado.svelte'

  let {
    fiscal,
    cuit,
    recargar,
    pedirPin,
    onCerrar,
    aviso = '',
  }: {
    fiscal: ReturnType<typeof crearClienteFiscal>
    cuit: CuitFiscal
    recargar: () => Promise<void>
    pedirPin: PedirPin
    onCerrar: () => void
    aviso?: string
  } = $props()

  const MAX_ARCHIVO = 64 * 1024

  let dialogo: HTMLDivElement | undefined = $state()
  let certPegado = $state('')
  // Contenido de los archivos: en memoria, sin mostrarse.
  let certArchivo = ''
  let claveArchivo = ''
  let nombreCert = $state('')
  let nombreClave = $state('')
  let estado = $state('')
  let error = $state('')
  let ocupado = $state(false)
  let pegar = $state(false)
  const hayAlgo = $derived(nombreCert !== '' || nombreClave !== '' || certPegado.trim() !== '')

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
    nombreCert = ''
    nombreClave = ''
    for (const i of dialogo?.querySelectorAll<HTMLInputElement>('input[type="file"]') ?? []) i.value = ''
  }

  function empezar(): void {
    estado = ''
    error = ''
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

  async function cargarCertificado(): Promise<void> {
    if (ocupado) return
    empezar()
    const cert = leerPEM(certPegado.trim() !== '' ? certPegado : certArchivo, 'certificado')
    if (!cert.ok) {
      error = cert.error
      return
    }
    const clave = leerPEM(claveArchivo, 'clave')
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
  titulo="Certificado nuevo de {cuit.razonSocial}"
  onCerrar={() => (ocupado ? undefined : onCerrar())}
  bind:dialogo
  tamano="h-[33.75em] max-w-[43.75em]"
  ariaCerrar="Cerrar"
  cerrarDeshabilitado={ocupado}
  onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, ocupado)}
>
  <p class="m-0 text-[1em] text-tinta-2">Elegí los dos archivos que te dio ARCA: el certificado y la clave. La clave solo se carga desde su archivo y no se muestra.</p>
  <Resultado {estado} error={error || aviso} />
  <div class="grid grid-cols-2 items-start gap-[0.75em]">
    {@render archivo('fiscal-crt', 'Archivo del certificado', 'Archivo del certificado (.crt)', 'Elegir archivo', nombreCert, '.crt,.pem,.cer', 'certificado')}
    {@render archivo('fiscal-key', 'Archivo de la clave', 'Archivo de la clave (.key)', 'Elegir archivo', nombreClave, '.key,.pem', 'clave')}
  </div>
  <div>
    <button type="button" class="boton-gestion" aria-expanded={pegar} onclick={() => (pegar = !pegar)}>Otra forma: pegar el certificado</button>
  </div>
  {#if pegar}
    <CampoGestion etiqueta="Certificado (PEM)" para="fiscal-cert-pem">
      <textarea id="fiscal-cert-pem" class="campo-gestion h-[5.9286em] resize-none px-[1em] py-[0.8571em] font-mono text-[0.875em] placeholder:font-caja" placeholder="o pegalo acá" bind:value={certPegado} spellcheck="false"></textarea>
    </CampoGestion>
  {/if}
  <p class="m-0 text-[0.9375em] text-tinta-2">Después de cargarlo, probá la conexión desde la ficha.</p>
  {#snippet pie()}
    <button type="button" class="boton-gestion" disabled={ocupado} onclick={onCerrar}>Cancelar</button>
    <button type="button" class="boton-gestion-primario" disabled={ocupado || !hayAlgo} onclick={() => void cargarCertificado()} aria-label="Cargar certificado · PIN"><Candado />Cargar certificado</button>
  {/snippet}
</MarcoModal>
