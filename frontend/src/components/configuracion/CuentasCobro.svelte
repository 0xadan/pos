<script lang="ts">
  // Cuentas de cobro (RF-07), con PIN (RN-21). T-PC1-24; Mercado Pago T-PC2-02; cobros y facturación T-PC2-09.
  // T-DIS-06 (lienzo Configuracion, relevamiento 7.1–7.8): «+ Conectar cuenta» arriba a la derecha; una tarjeta por
  // cuenta con su nombre, el CUIT y qué hace, la insignia «✓ Conectada» o «Manual», «Probar» (solo con Mercado Pago:
  // verifica el token sin PIN, como «Verificar de nuevo») y «Editar» (modal CuentaEditar con todo lo de antes).
  // Las dadas de baja van al final, en gris, con «Reactivar» y también «Editar» (sus datos se pueden cambiar).
  import { detalleCuenta, insigniaCuenta } from '../../lib/configuracionVista'
  import type { crearAdminCuentas, CuentaCobro } from '../../lib/cuentasApi'
  import { textosAvisos, type crearClienteMP } from '../../lib/cuentasMP'
  import { operador } from '../../stores/operador.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, GUARDADO, mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let {
    admin,
    cuentas,
    recargar,
    pedirPin,
    mp,
    abrirCuenta,
    abrirComisiones,
  }: {
    admin: ReturnType<typeof crearAdminCuentas>
    cuentas: CuentaCobro[]
    recargar: () => Promise<void>
    pedirPin: PedirPin
    mp: ReturnType<typeof crearClienteMP>
    /** Abre el alta (null) o la edición de una cuenta. */
    abrirCuenta: (id: number | null, origen: HTMLElement) => void
    /** Abre las comisiones de una cuenta activa (RN-26); el Cajero no las ve: la ruta es del Dueño. */
    abrirComisiones: (id: number, origen: HTMLElement) => void
  } = $props()

  let estado = $state('')
  let error = $state('')
  let probando = $state<number | null>(null)
  let pruebas = $state<Record<number, 'ok' | 'fallo'>>({})

  const esCajero = $derived(operador.estado.rol === 'CAJERO')
  const ordenadas = $derived([...cuentas.filter((c) => c.activo), ...cuentas.filter((c) => !c.activo)])

  async function conPin(accion: (pin: string) => Promise<unknown>): Promise<void> {
    estado = ''
    error = ''
    try {
      if (!(await pedirPin(accion))) return
      await recargar()
      estado = GUARDADO
    } catch (e) {
      error = mensajeDe(e)
    }
  }

  async function probar(c: CuentaCobro): Promise<void> {
    if (probando !== null) return
    estado = ''
    error = ''
    probando = c.id
    try {
      const avisos = textosAvisos((await mp.verificar(c.id)).avisos)
      pruebas[c.id] = 'ok'
      estado = [`${c.nombre}: conexión verificada.`, ...avisos].join(' ')
    } catch (e) {
      pruebas[c.id] = 'fallo'
      error = `${c.nombre}: ${mensajeDe(e)}`
    } finally {
      probando = null
    }
  }
</script>

<SeccionConfig titulo="Cuentas de cobro" descripcion="Las cuentas de Mercado Pago donde entran las transferencias, el QR y el Point. Cada una factura con su titular.">
  {#snippet accion()}
    <button type="button" class={CLASE_BOTON} onclick={(ev) => abrirCuenta(null, ev.currentTarget)}>+ Conectar cuenta</button>
  {/snippet}
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}
  <ul class="m-0 flex shrink-0 list-none flex-col gap-[0.75em] p-0">
    {#each ordenadas as c (c.id)}
      {@const ins = insigniaCuenta(c, pruebas[c.id])}
      <li
        class="flex items-center gap-[1em] rounded-[0.75em] border border-borde px-[1.125em] py-[1em] leading-[normal] {c.activo ? 'bg-superficie' : 'bg-suave'}"
        data-testid="cuenta-cobro-{c.id}"
      >
        <div class="min-w-0 flex-1">
          <div class="truncate text-[1.125em] font-bold {c.activo ? '' : 'text-tinta-2'}">{c.nombre}</div>
          <div class="truncate text-[0.875em] text-tinta-2" data-testid="detalle-cuenta">{detalleCuenta(c)}</div>
        </div>
        <Insignia tono={ins.tono} texto={ins.texto} testid="insignia-cuenta" />
        {#if c.activo && c.tieneToken}
          <button type="button" class={CLASE_BOTON_SUAVE} disabled={probando !== null} onclick={() => void probar(c)}>{probando === c.id ? 'Probando…' : 'Probar'}</button>
        {/if}
        {#if c.activo && !esCajero}
          <button type="button" class={CLASE_BOTON_SUAVE} data-testid="cuenta-comisiones-{c.id}" onclick={(ev) => abrirComisiones(c.id, ev.currentTarget)}>Comisiones</button>
        {/if}
        {#if !c.activo}
          {#if c.tieneToken}
            <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => void conPin((pin) => mp.quitar(c.id, pin))}>Quitar Mercado Pago</button>
          {/if}
          <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => void conPin((pin) => admin.activarCuenta(c.id, true, pin))}>Reactivar</button>
        {/if}
        <button type="button" class={CLASE_BOTON_SUAVE} onclick={(ev) => abrirCuenta(c.id, ev.currentTarget)}>Editar</button>
      </li>
    {/each}
  </ul>
</SeccionConfig>
