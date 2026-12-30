<script lang="ts">
  // Cobro de la cuenta desde la ficha del cliente (RF-21, RF-44, RF-71, RN-15, RN-21, RN-22; ADR 0062). T-DIS-12
  // (propuesta 0058): ya no es un modal aparte, sino el mismo de la caja (`ModalCobroCC`, Alt+W) con el cliente fijo y
  // todos los medios (Efectivo, y Transferencia, QR o Tarjeta cargados a mano contra una cuenta de cobro). El cobro, la
  // `clave_solicitud` por cobro sin resolver, el pendiente guardado, «Reintentar» y «Ver cuenta» son los de
  // `stores/flujoCobroCC`: acá solo se ponen lo que en la caja pone CajaPC: las teclas (Enter cobra, Esc o Alt+V
  // cierran, salvo mientras se envía) y la ventanita del PIN del Dueño para el Cajero con un medio digital (RN-21).
  // La lectura del lector se ignora (RN-15): lo hace Clientes y el modal deshace la ráfaga en sus campos.
  import { onMount } from 'svelte'
  import type { Cliente, ResultadoCobroCC } from '../../lib/clientesApi'
  import { crearClienteCuentas, type CuentaCobro } from '../../lib/cuentasApi'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../teclado/volver'
  import { cobrosRecibidos } from '../../stores/cobrosRecibidos.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { transferenciaRepetida } from '../../stores/transferenciaRepetida.svelte'
  import { ventanaPin } from '../../stores/ventanaPin.svelte'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import ModalCobroCC from '../ModalCobroCC.svelte'
  import VentanaPin from '../base/VentanaPin.svelte'
  import VentanaTransferenciaRepetida from '../cobro/VentanaTransferenciaRepetida.svelte'

  interface Props {
    cliente: Cliente
    alCobrar: (r: ResultadoCobroCC) => void
    alCerrar: () => void
    /** «Ver cuenta» tras el 409: la ficha se relee (ya está abierta). Sin definir, solo se cierra el modal. */
    alVerCuenta?: () => void
    /** El cobro anulado que se carga de nuevo (ADR 0126): con ese monto y, si era de otro, eligiendo a quién. */
    deNuevo?: { montoCentavos: number; aOtro: boolean } | null
  }
  let { cliente, alCobrar, alCerrar, alVerCuenta, deNuevo = null }: Props = $props()

  let cuentas = $state<CuentaCobro[]>([])
  let operando = $state(false)
  let modalRef = $state<{ confirmar(): Promise<void>; volver(): boolean }>()
  let ventanaPinRef = $state<{ confirmar(): Promise<void> }>()

  onMount(() => {
    // Sin red se sigue solo con Efectivo (el efectivo anda igual).
    void crearClienteCuentas(api)
      .listar()
      .then((c) => (cuentas = c))
      .catch(() => {})
  })

  function cerrar(): void {
    if (operando) return
    alCerrar()
  }

  /** Teclas del modal (en la caja las reparte CajaPC): con la ventanita del PIN abierta mandan sobre ella. */
  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat) return
    const pinAbierto = ventanaPin.pedido !== null && !ventanaPin.oculta
    if (esTeclaVolver(ev)) {
      usarTecla(ev)
      if (transferenciaRepetida.abierta) transferenciaRepetida.esLaMisma()
      else if (pinAbierto) ventanaPin.cancelar()
      else if (!(modalRef?.volver() ?? false)) cerrar()
      return
    }
    if (ev.key !== 'Enter') return
    // RN-15: la lectura del lector no confirma, no reintenta ni aprieta el botón enfocado.
    if (esDeRafaga(ev)) return ev.preventDefault()
    if (ev.target instanceof HTMLButtonElement) return
    ev.preventDefault()
    if (transferenciaRepetida.abierta) return // Enter no elige si es la misma transferencia (RN-03)
    if (pinAbierto) void ventanaPinRef?.confirmar()
    else if (!ventanaPin.abierta) void modalRef?.confirmar()
  }
</script>

<svelte:window onkeydown={alTeclear} />

<ModalCobroCC
  bind:this={modalRef}
  {cuentas}
  clientePreseleccionadoId={cliente.id}
  clienteFijo
  onCobrado={(r) => {
    cobrosRecibidos.releerTrasCobro() // el pago pudo usar un cobro recibido: el número del menú baja
    alCobrar(r)
  }}
  onEnviandoChange={(v) => (operando = v)}
  onCerrar={cerrar}
  onVerCuenta={() => (alVerCuenta ? alVerCuenta() : alCerrar())}
  montoInicialCentavos={deNuevo?.montoCentavos}
  {...deNuevo?.aOtro ? { clientePreseleccionadoId: null, clienteFijo: false, onVerCuenta: undefined } : {}}
/>

{#if transferenciaRepetida.pregunta}
  <VentanaTransferenciaRepetida pregunta={transferenciaRepetida.pregunta} onEsOtra={transferenciaRepetida.esOtra} onEsLaMisma={transferenciaRepetida.esLaMisma} />
{/if}

{#if ventanaPin.pedido && !ventanaPin.oculta}
  <VentanaPin
    bind:this={ventanaPinRef}
    pedido={ventanaPin.pedido}
    errorInicial={ventanaPin.errorDirecto}
    enviando={ventanaPin.enviando}
    onEnviandoChange={(v) => ventanaPin.fijarEnviando(v)}
    onTerminar={() => ventanaPin.terminar()}
    onCancelar={() => ventanaPin.cancelar()}
  />
{/if}
