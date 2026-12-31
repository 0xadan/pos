<script lang="ts">
  import { cuandoVisible, fechaDMA4 } from '../../lib/fechaAR'
  import AvisoPasar from '../componentes/AvisoPasar.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { conMas, rotuloRol } from '../lib/accesoCelular'
  import type { Operador } from '../lib/apiCelular'
  import type { CuentasMas } from '../lib/cuentasMas'
  import { detalleGuardadas } from '../lib/textoSinSistema'
  import type { Resumen } from '../lib/ventaSinSistema'

  let {
    operador,
    nombre,
    vinculado,
    instalada,
    cambiar,
    instalar,
    cuentas = {},
    simple = false,
    copia = null,
    guardadas = undefined,
    puedePasar = false,
    porError = 0,
  }: {
    operador: Operador
    nombre: string
    vinculado: string | null
    instalada: boolean
    cambiar: () => void
    instalar: () => void
    cuentas?: CuentasMas
    /** Vista simple: lo demás ya está en el Inicio (lámina 04f). */
    simple?: boolean
    /** De cuándo son los datos guardados. */
    copia?: Date | null
    /** Las ventas sin sistema que hay en el celular; undefined = ninguna. */
    guardadas?: Resumen
    /** Con conexión se pueden pasar a la caja. */
    puedePasar?: boolean
    /** Cargadas por error sin informar. */
    porError?: number
  } = $props()
</script>

<main class="cuerpo">
  {#if conMas(operador.rol)}
    {#if guardadas && puedePasar}<AvisoPasar cantidad={guardadas.cantidad} totalCentavos={guardadas.totalCentavos} {porError} />{/if}
    <div class="panel">
      {#if simple && operador.rol === 'DUENO'}
        <a class="renglon" href="#/mas/hoy"><Icono nombre="lista" /><span class="t"><b>Vendido hoy</b></span><Icono nombre="ir" clase="ir" /></a>
      {/if}
      <a class="renglon" href="#/mas/vender"><Icono nombre="cobro" /><span class="t"><b>Vender</b></span><Icono nombre="ir" clase="ir" /></a>
      {#if guardadas}
        <a class="renglon" href="#/sin-sistema/guardadas">
          <Icono nombre="reloj" /><span class="t"><b>Ventas guardadas</b><small>{detalleGuardadas(guardadas)}</small></span><Icono nombre="ir" clase="ir" />
        </a>
      {/if}
      <a class="renglon" href="#/mas/clientes">
        <Icono nombre="persona" /><span class="t"><b>Clientes y fiado</b>{#if cuentas.deben}<small>{cuentas.deben === 1 ? '1 debe' : `${cuentas.deben} deben`}</small>{/if}</span><Icono nombre="ir" clase="ir" />
      </a>
      <a class="renglon" href="#/mas/cobros">
        <Icono nombre="lista" /><span class="t"><b>Cobros recibidos</b>{#if cuentas.aRevisar}<small>{cuentas.aRevisar} a revisar</small>{/if}</span><Icono nombre="ir" clase="ir" />
      </a>
      <a class="renglon" href="#/mas/conteo">
        <Icono nombre="contar" /><span class="t"><b>Contar stock</b>{#if cuentas.conteo}<small>{cuentas.conteo}</small>{/if}</span><Icono nombre="ir" clase="ir" />
      </a>
      {#if operador.rol === 'DUENO'}
        <a class="renglon" href="#/mas/avisos">
          <Icono nombre="campana" /><span class="t"><b>Avisos</b>{#if cuentas.sinVer}<small>{cuentas.sinVer} sin ver</small>{/if}</span><Icono nombre="ir" clase="ir" />
        </a>
      {/if}
      {#if simple && operador.rol === 'DUENO'}
        <a class="renglon" href="#/asistente"><Icono nombre="asistente" /><span class="t"><b>Asistente</b></span><Icono nombre="ir" clase="ir" /></a>
      {/if}
      {#if simple}
        <a class="renglon" href="#/mas/vencen"><Icono nombre="calendario" /><span class="t"><b>Por vencer</b></span><Icono nombre="ir" clase="ir" /></a>
        <a class="renglon" href="#/mas/faltantes"><Icono nombre="falta" /><span class="t"><b>Faltantes</b></span><Icono nombre="ir" clase="ir" /></a>
        <a class="renglon" href="#/mas/notas"><Icono nombre="lapiz" /><span class="t"><b>Notas del turno</b></span><Icono nombre="ir" clase="ir" /></a>
        <a class="renglon" href="#/mas/datos">
          <Icono nombre="celular" /><span class="t"><b>Datos en el celular</b>{#if copia}<small>{cuandoVisible(copia)}</small>{/if}</span><Icono nombre="ir" clase="ir" />
        </a>
        {#if !instalada}
          <button type="button" class="renglon" onclick={instalar}>
            <Icono nombre="celular" /><span class="t"><b>Instalar la app</b></span><Icono nombre="ir" clase="ir" />
          </button>
        {/if}
      {/if}
    </div>
  {/if}
  {#if !simple}
    <h2 class="rotulo" class:primero={!conMas(operador.rol)}>Quién está</h2>
    <div class="panel">
      <div class="renglon">
        <Icono nombre="persona" /><span class="t"><b>{operador.nombre}</b><small>{rotuloRol(operador.rol)}</small></span>
      </div>
    </div>
    <button type="button" class="btn borde ancho" onclick={cambiar}>Cambiar de persona</button>
    <h2 class="rotulo">Este celular</h2>
    <div class="panel datos">
      <div class="dato"><span>Nombre</span><b>{nombre}</b></div>
      {#if vinculado !== null}<div class="dato"><span>Vinculado</span><b>{fechaDMA4(new Date(vinculado))}</b></div>{/if}
    </div>
    <div class="panel">
      <a class="renglon" href="#/mas/datos">
        <Icono nombre="celular" /><span class="t"><b>Datos en el celular</b>{#if copia}<small>{cuandoVisible(copia)}</small>{/if}</span><Icono nombre="ir" clase="ir" />
      </a>
      {#if !instalada}
        <button type="button" class="renglon" onclick={instalar}>
          <Icono nombre="celular" /><span class="t"><b>Instalar la app</b></span><Icono nombre="ir" clase="ir" />
        </button>
      {/if}
    </div>
  {/if}
</main>
