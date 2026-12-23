<script lang="ts">
  // Apertura del turno con el fondo fijo, como el lienzo FondoFijo (T-DIS-04 carril B; RF-20; C4: campo vacío, de
  // $0 a $100.000.000). Las teclas (Enter, Esc, Alt+V) las maneja la caja con teclado/caja.ts; acá las letras van
  // al campo (RN-15, modo Modal). Atajos $10.000 / $20.000 / $30.000 y teclado en pantalla (decisión 2).
  //
  // F4 ronda 1 de T-PC1-09 (PC táctil): el campo no pierde el foco. La ✕, las píldoras y el teclado no lo toman; si
  // se toca otra parte del modal o el velo, el foco vuelve al campo. También vuelve cuando cambian `error` o
  // `enviando`. «El último turno cerró…» sale de GET /api/caja/cierres?limite=1 (no exige turno).
  import { onMount } from 'svelte'
  import { crearClienteCaja } from '../lib/cajaApi'
  import { parsearCentavos } from '../lib/dinero'
  import { ATAJOS_FONDO, entradaDeCentavos, textoUltimoCierre } from '../lib/modalesDinero'
  import { entradaDesdeTexto, formatearEntrada } from '../lib/montoEntrada'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { aplicarTeclaNumerica, type TeclaNumerica } from '../lib/tecladoNumerico'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { api } from '../stores/sesion.svelte'
  import CampoGrande from './marco/CampoGrande.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import Pildoras from './marco/Pildoras.svelte'
  import TecladoNumerico from './marco/TecladoNumerico.svelte'

  let {
    texto = $bindable(''),
    error,
    enviando,
    onConfirmar,
    onCancelar,
    onEditar,
  }: {
    /** Entrada canónica de montoEntrada («20000», «1250,5»): la que entiende validarFondo. */
    texto: string
    error: string | null
    enviando: boolean
    onConfirmar: () => void
    onCancelar: () => void
    onEditar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  let campo: HTMLInputElement | undefined = $state()
  let dialogo: HTMLDivElement | undefined = $state()
  let ultimoCierre = $state<string | null>(null)

  // Igual que validarFondo: «20000,» todavía no se entiende.
  const centavos = $derived(parsearCentavos(texto))
  const atajo = $derived(ATAJOS_FONDO.find((a) => a.centavos === centavos)?.id ?? null)
  // Lienzo 00f4 (CajaFondoFijo): el botón dice solo «Abrir turno»; el importe ya está en el campo.
  const rotulo = 'Abrir turno'

  onMount(() => {
    void caja
      .listarCierres(1)
      .then((l) => {
        if (l.length > 0) ultimoCierre = textoUltimoCierre(l[0].cierre, new Date())
      })
      .catch(() => {
        // Sin el dato no se muestra la línea: abrir el turno no depende de esto.
      })
  })

  // Al montar y cada vez que termina un intento (error nuevo o fin de la espera), el foco vuelve al campo.
  $effect(() => {
    void error
    void enviando
    campo?.focus()
  })

  function devolverFoco(): void {
    queueMicrotask(() => {
      if (campo?.isConnected && document.activeElement !== campo) campo.focus()
    })
  }

  function alEnfocar(ev: FocusEvent): void {
    if (ev.target !== campo) devolverFoco()
  }

  function alDesenfocar(ev: FocusEvent): void {
    const destino = ev.relatedTarget
    if (destino === null || (destino instanceof Node && dialogo?.contains(destino))) devolverFoco()
  }

  // RN-15: una ráfaga del lector en el campo se deshace (como Movimiento).
  const guarda = crearGuardaRafaga<{ texto: string }>({
    capturar: () => ({ texto }),
    aplicar: (p) => {
      texto = p.texto
    },
    esDeRafaga,
  })

  function alEscribir(ev: Event): void {
    const c = ev.currentTarget as HTMLInputElement
    const e = entradaDesdeTexto(c.value)
    if (!guarda.restaurarSi(ev, (p) => e === entradaDesdeTexto(p.texto))) {
      texto = e
      onEditar()
    }
    c.value = formatearEntrada(texto)
  }

  function alTecla(t: TeclaNumerica): void {
    if (enviando) return
    texto = aplicarTeclaNumerica(texto, t)
    onEditar()
  }

  function elegirAtajo(id: string): void {
    const a = ATAJOS_FONDO.find((x) => x.id === id)
    if (enviando || a === undefined) return
    texto = entradaDeCentavos(a.centavos)
    onEditar()
  }
</script>

<MarcoModal
  titulo="Abrí el turno para vender"
  onCerrar={onCancelar}
  bind:dialogo
  tamano="h-[37.5em] max-w-[51.25em]"
  idTitulo="titulo-fondo-fijo"
  testid="modal-fondo-fijo"
  cerrarDeshabilitado={enviando}
  onfocusin={alEnfocar}
  onfocusout={alDesenfocar}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex min-w-0 flex-1 flex-col gap-[0.75em]">
      {#if ultimoCierre}
        <p class="nota-modal tabular-nums leading-[normal]" data-testid="fondo-ultimo-cierre">{ultimoCierre}</p>
      {/if}
      <CampoGrande id="campo-fondo-fijo" etiqueta="¿Con cuánto efectivo arranca el cajón?" valor={formatearEntrada(texto)} onInput={alEscribir} bind:campo />
      <Pildoras opciones={ATAJOS_FONDO} elegido={atajo} onElegir={elegirAtajo} etiqueta="Importes rápidos" testid="fondo-atajo" deshabilitado={enviando} />
      {#if error}
        <p class="text-[0.9375em] font-semibold text-error" role="alert">{error}</p>
      {/if}
    </div>
    <TecladoNumerico onTecla={alTecla} deshabilitado={enviando} />
  </div>

  {#snippet pie()}
    <button
      type="button"
      tabindex="-1"
      class="boton-primario"
      data-testid="fondo-confirmar"
      disabled={enviando}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={onConfirmar}>{rotulo}</button
    >
  {/snippet}
</MarcoModal>
