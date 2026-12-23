<script lang="ts">
  // Importe (> $0) de un código genérico 01–09 (RF-28, CP-01; plan T-PC1-10). Desde T-DIS-04 (carril A) es el
  // lienzo Genérico: marco común de 820×500, «Fiambres · importe libre» (con «· ×N» si hay multiplicador N*,
  // maestro §5), campo grande con el formato adentro («$2.500»), atajos $500 / $1.000 / $2.000 y teclado
  // numérico en pantalla. Enter, Esc y Alt+V los resuelve la caja (teclado/caja.ts); en modo Modal las letras
  // no son comandos y el foco queda en el campo (RN-15). Al padre le llega el importe sin la coma final.
  import { ATAJOS_IMPORTE, entradaDeAtajoImporte } from '../lib/atajosValores'
  import { conComaDecimal, entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { aplicarTeclaNumerica, type TeclaNumerica } from '../lib/tecladoNumerico'
  import { esDeRafaga } from '../teclado/lectorDom'
  import MarcoModal from './marco/MarcoModal.svelte'
  import CampoGrande from './marco/CampoGrande.svelte'
  import TecladoNumerico from './marco/TecladoNumerico.svelte'

  let {
    codigo,
    nombre = null,
    multiplicador = 1,
    texto = $bindable(''),
    error,
    enviando,
    onConfirmar,
    onCancelar,
    onEditar,
  }: {
    codigo: string
    nombre?: string | null
    multiplicador?: number
    texto: string
    error: string | null
    enviando: boolean
    onConfirmar: () => void
    onCancelar: () => void
    onEditar: () => void
  } = $props()

  let campo: HTMLInputElement | undefined = $state()
  /** Entrada canónica en pesos ("2500", "1250,5" y, mientras se escribe, "1250,"). */
  let entrada = $state(entradaDesdeTexto(texto))

  const titulo = $derived(
    `${nombre ?? `Genérico ${codigo}`} · importe libre${multiplicador > 1 ? ` · ×${multiplicador}` : ''}`,
  )

  $effect(() => {
    void error
    void enviando
    campo?.focus()
  })

  function retenerFoco(ev: Event): void {
    if (ev.target !== campo) ev.preventDefault()
  }

  function poner(e: string): void {
    entrada = e
    texto = sinComaFinal(e)
    onEditar()
  }

  function alEditar(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    poner(entradaDesdeTexto(el.value))
    el.value = formatearEntrada(entrada)
  }

  function alTeclear(ev: KeyboardEvent): void {
    // El punto del teclado numérico es la coma decimal; los puntos pegados son miles (lib/montoEntrada).
    if (ev.key === '.' && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !esDeRafaga(ev)) {
      ev.preventDefault()
      poner(conComaDecimal(entrada))
    }
  }

  function teclaNumerica(t: TeclaNumerica): void {
    if (!enviando) poner(aplicarTeclaNumerica(entrada, t))
  }
</script>

<MarcoModal
  {titulo}
  onCerrar={onCancelar}
  idTitulo="titulo-generico-importe"
  tamano="h-[31.25em] max-w-[51.25em]"
  cerrarDeshabilitado={enviando}
  testid="modal-generico"
>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="flex min-h-0 flex-1 gap-[1em]" onmousedown={retenerFoco}>
    <div class="flex min-w-0 flex-1 flex-col gap-[0.75em]">
      <CampoGrande
        id="campo-generico-importe"
        etiqueta="Importe"
        valor={formatearEntrada(entrada)}
        onInput={alEditar}
        onKeydown={alTeclear}
        bind:campo
      />
      <div class="flex flex-wrap gap-[0.5em]">
        {#each ATAJOS_IMPORTE as a (a.rotulo)}
          <button
            type="button"
            tabindex="-1"
            disabled={enviando}
            data-testid="atajo-valor"
            class="h-[3em] min-h-[44px] rounded-full border border-borde bg-white px-[1em] text-[0.9375em] font-semibold tabular-nums text-tinta hover:bg-fondo disabled:opacity-60"
            onmousedown={(ev) => ev.preventDefault()}
            onclick={() => poner(entradaDeAtajoImporte(a))}>{a.rotulo}</button
          >
        {/each}
      </div>
      {#if error}
        <p class="font-semibold text-error" role="alert">{error}</p>
      {/if}
    </div>
    <TecladoNumerico onTecla={teclaNumerica} deshabilitado={enviando} />
  </div>
  {#snippet pie()}
    <button type="button" class="boton-primario" tabindex="-1" disabled={enviando} onmousedown={(ev) => ev.preventDefault()} onclick={onConfirmar}
      >Agregar</button
    >
  {/snippet}
</MarcoModal>
