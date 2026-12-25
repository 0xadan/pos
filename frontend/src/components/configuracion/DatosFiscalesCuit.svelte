<script lang="ts">
  // Certificado nuevo de un CUIT (RF-09), con PIN del Dueño (RN-21): lámina H-Certificado-estados. Los datos para la
  // factura y la prueba de la conexión viven en la ficha del CUIT. La clave se lee del archivo a memoria, nunca se
  // muestra y se descarta al enviar o cerrar (RNF-04). T-PC3-01.
  import { onMount } from 'svelte'
  import { facturasAtrasadasDe, type CuitFiscal, type crearClienteFiscal } from '../../lib/fiscalApi'
  import { leerPEM } from '../../lib/fiscalVista'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { mensajeDe, type PedirPin } from './comun'
  import FacturasAtrasadas from './FacturasAtrasadas.svelte'
  import { recuperarFoco } from './foco'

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
  let atrasadas: { preguntar: FacturasAtrasadas['preguntar'] } | undefined = $state()
  const hayAlgo = $derived(nombreCert !== '' || nombreClave !== '' || certPegado.trim() !== '')

  onMount(() => {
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
      const enviar = (confirmadas: boolean): Promise<boolean> => pedirPin((pin) => fiscal.cargarCertificado(cuit.cuit, cert.pem, clave.pem, pin, confirmadas))
      const hecho = await enviar(false).catch(async (e: unknown) => {
        const van = facturasAtrasadasDe(e)
        if (!van) throw e
        return ((await atrasadas?.preguntar(van)) ?? false) && (await enviar(true))
      })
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

{#snippet archivo(id: string, rotulo: string, aria: string, nombre: string, accept: string, tipo: 'certificado' | 'clave')}
  <div class="flex min-w-0 flex-col gap-0.75">
    <span class="text-minimo font-semibold text-tinta-suave">{rotulo}</span>
    <label for={id} class="flex h-8.5 cursor-pointer items-center gap-2 rounded-control border border-dashed border-borde-control bg-superficie px-2.5 text-control font-semibold focus-within:border-azul hover:bg-azul-muy-claro">
      <span class="min-w-0 truncate">{nombre || 'Elegir archivo'}</span>
      <input {id} class="sr-only" type="file" {accept} aria-label={aria} onchange={(ev) => void elegir(ev, tipo)} />
    </label>
  </div>
{/snippet}

<Ventana titulo="Certificado nuevo de {cuit.razonSocial}" tamano="max-w-175" cerrarDeshabilitado={ocupado} onCerrar={onCerrar} bind:dialogo>
  <p class="m-0 text-control text-tinta-suave">Elegí los dos archivos que te dio ARCA: el certificado y la clave. La clave solo se carga desde su archivo y no se muestra.</p>
  {#if estado}<Aviso tipo="listo" titulo={estado} />{/if}
  {#if error || aviso}<Aviso tipo="error" titulo={error || aviso} rol="alert" />{/if}
  <div class="grid grid-cols-2 items-start gap-2">
    {@render archivo('fiscal-crt', 'Archivo del certificado', 'Archivo del certificado (.crt)', nombreCert, '.crt,.pem,.cer', 'certificado')}
    {@render archivo('fiscal-key', 'Archivo de la clave', 'Archivo de la clave (.key)', nombreClave, '.key,.pem', 'clave')}
  </div>
  <div><Boton tamano="chico" variante="fantasma" aria-expanded={pegar} onclick={() => (pegar = !pegar)}>Otra forma: pegar el certificado</Boton></div>
  {#if pegar}
    <div class="flex flex-col gap-0.75">
      <label for="fiscal-cert-pem" class="text-minimo font-semibold text-tinta-suave">Certificado (PEM)</label>
      <textarea id="fiscal-cert-pem" class="h-28 resize-none rounded-control border border-borde-control bg-superficie px-2.5 py-2 font-mono text-detalle" placeholder="o pegalo acá" bind:value={certPegado} spellcheck="false"></textarea>
    </div>
  {/if}
  <p class="m-0 text-control text-tinta-suave">Después de cargarlo, probá la conexión desde la ficha.</p>
  {#snippet pie()}
    <Boton disabled={ocupado} onclick={onCerrar}>Volver</Boton>
    <Boton variante="principal" icono="candado" disabled={ocupado || !hayAlgo} onclick={() => void cargarCertificado()} aria-label="Cargar certificado · PIN">Cargar certificado</Boton>
  {/snippet}
</Ventana>

<FacturasAtrasadas bind:this={atrasadas} />
