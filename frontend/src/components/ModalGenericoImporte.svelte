<script lang="ts">
  import { untrack } from 'svelte'
  // Importe (> $0) de un código genérico 01–09 (RF-28, CP-01; plan T-PC1-10). Desde T-DIS-04 (carril A) es el
  // lienzo C-Importe-libre: «Importe libre», importe y cantidad (el multiplicador N*, maestro §5) y atajos
  // $500 / $1.000 / $2.000. Enter, Esc y Alt+V los resuelve la caja (teclado/caja.ts); en modo Modal las letras
  // no son comandos y el foco queda en el campo (RN-15). Al padre le llega el importe sin la coma final.
  import { ATAJOS_IMPORTE, entradaDeAtajoImporte } from '../lib/atajosValores'
  import { conComaDecimal, entradaDesdeTexto, esPuntoNumerico, formatearEntrada, marcaPuntoDecimal, sinComaFinal } from '../lib/montoEntrada'
  import { parsearMultiplicador } from '../lib/dinero'
  import { ticket } from '../stores/ticket.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import AvisoPuntoDecimal from './AvisoPuntoDecimal.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import Icono from './base/Icono.svelte'
  import Ventana from './base/Ventana.svelte'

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

  let marcaPunto = $state<string | null>(null)

  let campoCantidad: HTMLInputElement | undefined = $state()
  /** La cantidad es el multiplicador «N*» de la caja: editarla la cambia ahí (lo que se manda no cambia). */
  let cantidad = $state(untrack(() => String(multiplicador)))

  function alEditarCantidad(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    cantidad = el.value.replace(/\D/g, '').slice(0, 4)
    el.value = cantidad
    ticket.fijarMultiplicador(parsearMultiplicador(cantidad === '' ? '1' : cantidad) ?? multiplicador)
    onEditar()
  }

  $effect(() => {
    void error
    void enviando
    if (document.activeElement !== campoCantidad) campo?.focus()
  })

  function retenerFoco(ev: Event): void {
    if (!(ev.target instanceof HTMLInputElement)) ev.preventDefault()
  }

  function poner(e: string): void {
    entrada = e
    texto = sinComaFinal(e)
    onEditar()
  }

  function alEditar(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    marcaPunto = marcaPuntoDecimal(el.value)
    poner(entradaDesdeTexto(el.value))
    el.value = mostrar(entrada)
  }

  function alTeclear(ev: KeyboardEvent): void {
    // El punto del teclado numérico es la coma decimal; los demás puntos son miles (lib/montoEntrada).
    if (esPuntoNumerico(ev) && !esDeRafaga(ev)) {
      ev.preventDefault()
      poner(conComaDecimal(entrada))
    }
  }

  // Como el lienzo, el signo va en la unidad del campo y no dentro del número.
  const mostrar = (e: string): string => formatearEntrada(e).replace('$', '')
</script>

<Ventana
  titulo={nombre ?? `Genérico ${codigo}`}
  tituloSufijo="Importe libre"
  onCerrar={onCancelar}
  idTitulo="titulo-generico-importe"
  tamano="max-w-100"
  cerrarDeshabilitado={enviando}
  testid="modal-generico"
>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="flex flex-col gap-3" onmousedown={retenerFoco}>
    <div class="flex gap-3">
      <Campo
        id="campo-generico-importe"
        rotulo="Importe"
        class="flex-2"
        inputmode="decimal"
        value={mostrar(entrada)}
        unidad="$"
        oninput={alEditar}
        onkeydown={alTeclear}
        invalido={!!error}
        aria-describedby={error ? 'generico-error' : undefined}
        bind:elemento={campo}
      />
      <Campo
        id="campo-generico-cantidad"
        rotulo="Cantidad"
        class="flex-1"
        inputmode="numeric"
        value={cantidad}
        oninput={alEditarCantidad}
        disabled={enviando}
        bind:elemento={campoCantidad}
      />
    </div>
    <AvisoPuntoDecimal marca={marcaPunto} {entrada} />
    <div class="flex gap-1.5">
      {#each ATAJOS_IMPORTE as a (a.rotulo)}
        <Boton sinFoco class="h-8! flex-1" disabled={enviando} data-testid="atajo-valor" onclick={() => poner(entradaDeAtajoImporte(a))}>{a.rotulo}</Boton>
      {/each}
    </div>
    {#if error}
      <p id="generico-error" class="m-0 flex items-center gap-1 text-minimo font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={13} />{error}</p>
    {/if}
  </div>
  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onCancelar}>Volver</Boton>
    <Boton variante="principal" sinFoco icono="listo" disabled={enviando} onclick={onConfirmar}>Agregar al ticket</Boton>
  {/snippet}
</Ventana>
