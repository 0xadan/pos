<script lang="ts">
  // Enviar pedido (RF-90, CP-70; T-PC6-02, dibujos PedidoEnviar, PedidoEnviarCostos, PedidoEnviarCopiado y
  // PedidoEnviarSinTelefono). El texto y el enlace los arma el backend. La ventana de WhatsApp se abre en el mismo
  // clic, antes de cualquier espera, para que el navegador no la bloquee; si no hay enlace o falla, se cierra.
  import { onDestroy } from 'svelte'
  import { crearAudioWeb } from '../../../lib/audio'
  import type { ClienteReposicion, Pedido } from '../../../lib/reposicionApi'
  import MarcoModal from '../../marco/MarcoModal.svelte'

  interface Props {
    pedido: Pedido
    reposicionApi: ClienteReposicion
    alEnviado: (p: Pedido) => void
    /** Falló el envío: la pantalla decide qué mostrar (409 → pedido enviado; otros → aviso). */
    alError: (e: unknown) => void
    alCerrar: () => void
  }
  let { pedido, reposicionApi, alEnviado, alError, alCerrar }: Props = $props()

  const audio = crearAudioWeb()
  let enviando = $state(false)
  let copiado = $state(false)
  let timer: ReturnType<typeof setTimeout> | null = null

  async function copiar(): Promise<void> {
    try {
      await navigator.clipboard.writeText(pedido.textoVistaPrevia)
      copiado = true
      if (timer !== null) clearTimeout(timer)
      timer = setTimeout(() => (copiado = false), 2000)
    } catch {
      audio.error()
    }
  }

  async function enviar(): Promise<void> {
    if (enviando) return
    enviando = true
    // Antes de cualquier await: lo permite el clic del usuario.
    const ventana = pedido.telefonoValido ? window.open('about:blank', '_blank') : null
    try {
      const r = await reposicionApi.enviar(pedido.id)
      if (ventana !== null && !ventana.closed) {
        if (r.urlWhatsapp) ventana.location.href = r.urlWhatsapp
        else ventana.close()
      }
      alEnviado(r)
    } catch (e) {
      if (ventana !== null && !ventana.closed) ventana.close()
      enviando = false
      alError(e)
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      if (!enviando) alCerrar()
    }
  }

  onDestroy(() => {
    if (timer !== null) clearTimeout(timer)
  })
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Enviar pedido" onCerrar={alCerrar} cerrarDeshabilitado={enviando} tamano="h-[37.5em] max-w-[40em]" ariaCerrar="Cerrar" testid="modal-enviar-pedido" alinearPie="libre">
  <div class="flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]">
    <span class="text-[0.9375em] text-tinta-2">Para</span>
    <span class="min-w-0 flex-1 truncate text-[1.25em] font-bold" data-testid="enviar-para">{pedido.proveedorNombre}</span>
    {#if pedido.proveedorTelefono}<span class="text-[0.9375em] tracking-[0.04em] whitespace-nowrap text-tinta-2 tabular-nums" data-testid="enviar-telefono">{pedido.proveedorTelefono}</span>{/if}
  </div>
  <div class="min-h-[6em] flex-1 overflow-y-auto rounded-[0.75em] bg-fondo px-[1.125em] py-[1em] leading-[1.5] whitespace-pre-line tabular-nums" data-testid="enviar-vista-previa">{pedido.textoVistaPrevia}</div>
  <div class="shrink-0 text-[0.9375em] text-tinta-2">Después de enviarlo no se puede editar.</div>
  {#if !pedido.telefonoValido}<div class="shrink-0 text-[0.9375em] font-semibold text-aviso-texto" data-testid="enviar-sin-telefono">Este proveedor no tiene un teléfono válido: copiá el texto y marcá el pedido como enviado.</div>{/if}

  {#snippet pie()}
    <button type="button" class="boton-secundario" data-foco-inicial data-testid="enviar-volver" disabled={enviando} onclick={alCerrar}>Volver</button>
    <span class="flex-1"></span>
    {#if !pedido.telefonoValido}<button type="button" class="boton-secundario" disabled>Sin teléfono</button>{/if}
    <button type="button" class="boton-secundario {copiado ? 'border-exito-borde! bg-exito-fondo! text-exito-texto!' : ''}" data-testid="enviar-copiar" onclick={() => void copiar()}>{copiado ? '✓ Copiado' : 'Copiar texto'}</button>
    <button type="button" class="boton-primario" disabled={enviando} data-testid="enviar-confirmar" onclick={() => void enviar()}
      >{pedido.telefonoValido ? 'Enviar por WhatsApp' : 'Marcar como enviado'}</button
    >
  {/snippet}
</MarcoModal>
