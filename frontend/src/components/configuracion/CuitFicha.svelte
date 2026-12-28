<script lang="ts">
  // Ficha de un negocio que factura (RF-09, RF-11, RF-54, RF-70, RN-21; láminas H-Facturacion-y-tope y
  // H-Certificado-estados): «Conexión con ARCA», «Tope y proyección», «Datos que salen en la factura» y «Rubros que
  // factura». Lo cambiado se guarda junto, con un PIN, desde el «Guardar» de la sección; cada
  // parte va en su pedido de siempre y la que ya salió no se repite. El certificado nuevo se carga en su ventana.
  import { onMount, tick, untrack, type Snippet } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { cuitConGuiones } from '../../lib/conciliacionVista'
  import { formatearPantalla } from '../../lib/dinero'
  import type { crearAdminCuentas, CuitMonotributo } from '../../lib/cuentasApi'
  import { facturasAtrasadasDe, type CuitFiscal, type crearClienteFiscal } from '../../lib/fiscalApi'
  import { cartelConexionArca, TEXTO_MODO_PRUEBA, validarFormFiscal } from '../../lib/fiscalVista'
  import type { Rubro } from '../../lib/productosApi'
  import type { CuitTope } from '../../lib/topeApi'
  import { fechaDesdeTexto, textoDesdeFecha, textoProyeccion } from '../../lib/topeVista'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Estado from '../base/Estado.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import GuardarPanel from './GuardarPanel.svelte'
  import Panel from '../base/Panel.svelte'
  import FacturadoAfuera from './FacturadoAfuera.svelte'
  import FacturasAtrasadas from './FacturasAtrasadas.svelte'
  import { mensajeDe, type PedirPin } from './comun'
  import { fechaDMA4, horaAR, sinTirar } from '../../lib/fechaAR'

  let {
    c,
    f,
    tope,
    entorno = '',
    fiscal,
    admin,
    pedirPin,
    recargar,
    rubros,
    topeDni = null,
    abrirCertificado,
    onResultado,
    onTopeCambiado,
    cambios = $bindable(false),
    pie,
  }: {
    c: CuitMonotributo
    f?: CuitFiscal
    tope: CuitTope | null
    entorno?: string
    fiscal: ReturnType<typeof crearClienteFiscal>
    admin: ReturnType<typeof crearAdminCuentas>
    pedirPin: PedirPin
    recargar: () => Promise<void>
    rubros: () => Promise<Rubro[]>
    /** Desde cuánto se pide el DNI (RN-09), en centavos. */
    topeDni?: number | null
    abrirCertificado?: (origen: HTMLElement) => void
    onResultado: (r: { estado?: string; error?: string }) => void
    /** Cambió lo facturado afuera: releer el tope. */
    onTopeCambiado?: () => void
    cambios?: boolean
    pie?: Snippet
  } = $props()


  const inicial = () => ({
    razon: c.razonSocial,
    domicilio: f?.domicilio ?? '',
    inicio: textoDesdeFecha(f?.inicioActividades ?? ''),
    iibb: f?.iibb ?? '',
    pv: f?.puntoVenta == null ? '' : String(f.puntoVenta),
    cat: f?.categoria ?? '',
  })
  let base = $state(untrack(inicial))
  let v = $state(untrack(inicial))
  let listaRubros = $state<Rubro[]>([])
  let guardados = $state<number[]>([])
  let marcados = $state<number[]>([])
  let rubrosCargados = $state(false)
  let errores = $state<Record<string, string>>({})
  let ocupado = $state(false)
  let atrasadas: { preguntar: FacturasAtrasadas['preguntar'] } | undefined = $state()
  let probando = $state(false)
  let probado = $state('')
  let falloPrueba = $state('')
  // ARCA no contestó (no es un problema de lo cargado).
  let arcaCaida = $state(false)
  let entornoVisto = $state('')

  const rubrosCambiados = $derived(marcados.length !== guardados.length || !marcados.every((id) => guardados.includes(id)))
  const cambioDatos = $derived(v.domicilio !== base.domicilio || v.inicio !== base.inicio || v.iibb !== base.iibb || v.pv !== base.pv || v.cat !== base.cat)
  const cambio = $derived(cambioDatos || v.razon !== base.razon || rubrosCambiados)
  $effect(() => {
    cambios = cambio
  })

  const cert = $derived(f?.certificado)
  const vence = $derived(cert?.vence ? fechaDMA4(new Date(cert.vence)) : '—')
  const cargado = $derived(cert?.cargadoEn ? fechaDMA4(new Date(cert.cargadoEn)) : '—')
  const ultimaPrueba = $derived.by(() => {
    if (probado) return `hoy ${probado}`
    if (!f?.probadoEn) return ''
    const d = new Date(f.probadoEn)
    const hora = sinTirar(horaAR)(d)
    return fechaDMA4(d) === fechaDMA4(new Date()) ? `hoy ${hora}` : `el ${fechaDMA4(d)} ${hora}`
  })
  const produccion = $derived((entornoVisto || entorno) === 'produccion')
  const cartel = $derived(cartelConexionArca({ produccion, ultimaPrueba, puntoVenta: f?.puntoVenta ?? null, vence }))
  const faltaPv = $derived(f !== undefined && f.puntoVenta === null)
  // Sin el certificado sano o sin punto de venta no hay cartel que diga si es prueba o producción (F-026).
  const entornoALaVista = $derived(faltaPv || ['SIN_CERTIFICADO', 'VENCIDO', 'POR_VENCER'].includes(cert?.estado ?? ''))
  // El punto de venta que falta se pide arriba solo con el certificado sano; si el panel de arriba está ocupado con el
  // certificado, se carga abajo con el resto de los datos.
  const pvArriba = $derived(faltaPv && !['SIN_CERTIFICADO', 'VENCIDO', 'POR_VENCER'].includes(cert?.estado ?? ''))

  // El «Guardar» de la sección guarda por partes (propuesta 0149). El tope y los datos de la factura se guardan juntos: ARCA los pide
  // todos en el mismo formulario.
  type PanelCuit = 'arca' | 'tope' | 'factura' | 'rubros'
  const cambioTope = $derived(v.cat !== base.cat)
  const cambioFactura = $derived(v.razon !== base.razon || v.domicilio !== base.domicilio || v.inicio !== base.inicio || v.iibb !== base.iibb)
  /** Lo que pasó al guardar se dice en su panel. */
  let ultimo = $state<{ panel: PanelCuit; estado: string; error: string } | null>(null)
  const resultado = (p: PanelCuit) => ({ estado: ultimo?.panel === p ? ultimo.estado : '', error: ultimo?.panel === p ? ultimo.error : '' })

  const barra = $derived(tope === null || tope.topeAnualCentavos === null || tope.porcentajePB === null ? null : Math.min(100, Math.max(0, Math.floor(tope.porcentajePB / 100))))
  const colorBarra = $derived(tope?.nivel === 'roja' || tope?.nivel === 'superado' ? 'bg-error' : tope?.nivel === 'amarilla' ? 'bg-atencion' : 'bg-azul')
  const alerta = $derived(tope !== null && (tope.nivel === 'amarilla' || tope.nivel === 'roja' || tope.nivel === 'superado'))
  const proyeccion = $derived.by(() => {
    if (tope === null) return 'Todavía no hay un tope cargado para este CUIT.'
    const p = tope.proyeccion
    if (p.tipo === 'meses') return `Estimación: a este ritmo pasás el tope en ${p.meses} ${p.meses === 1 ? 'mes' : 'meses'}.`
    return `${textoProyeccion(p)}.`
  })
  const CATEGORIAS = 'ABCDEFGHIJK'.split('')

  onMount(() => {
    void (async () => {
      try {
        const [rs, ids] = await Promise.all([rubros(), fiscal.leerRubros(c.cuit)])
        listaRubros = rs.filter((r) => r.activo || ids.includes(r.id))
        guardados = ids
        marcados = [...ids]
        rubrosCargados = true
      } catch (e) {
        onResultado({ error: mensajeDe(e) })
      }
    })()
  })

  // Con el certificado nuevo o la recarga llega otro objeto fiscal: lo no editado toma lo guardado.
  $effect(() => {
    void f
    void c
    untrack(() => {
      const nuevo = inicial()
      for (const k of Object.keys(nuevo) as (keyof typeof nuevo)[]) {
        if (v[k] === base[k]) v[k] = nuevo[k]
        base[k] = nuevo[k]
      }
    })
  })

  async function guardar(panel: PanelCuit): Promise<void> {
    if (ocupado || !cambio) return
    onResultado({})
    ultimo = null
    errores = {}
    const deRubros = panel === 'rubros'
    // El aviso de «Rubros» ya dice que hay que marcar uno.
    if (deRubros && marcados.length === 0) return
    /** Si lo que falta está en otro panel, el del botón dice dónde. */
    const enOtroPanel = (): void => {
      const suyos: Record<PanelCuit, string[]> = { arca: ['puntoVenta'], tope: ['categoria'], factura: ['razon', 'domicilio', 'iibb', 'inicioActividades'], rubros: [] }
      const con = (p: PanelCuit): boolean => suyos[p].some((k) => errores[k] !== undefined)
      if (con(panel)) return
      const error = con('arca') ? 'Revisá el punto de venta.' : con('tope') ? 'Revisá la categoría.' : 'Revisá los datos que salen en la factura.'
      ultimo = { panel, estado: '', error }
    }
    const razon = v.razon.trim()
    if (!deRubros && razon === '') {
      errores = { razon: 'Poné la razón social.' }
      return enOtroPanel()
    }
    let datos: Parameters<typeof fiscal.guardarDatos>[1] | null = null
    if (!deRubros && cambioDatos && f) {
      const inicio = v.inicio.trim()
      const r = validarFormFiscal({ domicilio: v.domicilio, inicioActividades: inicio === '' ? '' : (fechaDesdeTexto(inicio) ?? inicio), iibb: v.iibb, puntoVenta: v.pv, categoria: v.cat })
      if (!r.ok) {
        errores = r.errores.inicioActividades ? { ...r.errores, inicioActividades: 'Poné una fecha válida (dd/mm/aaaa).' } : r.errores
        return enOtroPanel()
      }
      datos = r.datos
    }
    const ids = [...marcados]
    let confirmadas = false
    const pasos: Array<[boolean, (pin: string) => Promise<unknown>]> = [
      [!deRubros && razon !== c.razonSocial, (pin) => admin.modificarCuit(c.cuit, razon, pin)],
      [datos !== null, (pin) => fiscal.guardarDatos(c.cuit, datos!, pin, confirmadas)],
      [deRubros && rubrosCambiados, (pin) => fiscal.guardarRubros(c.cuit, ids, pin)],
    ]
    const hechos: number[] = []
    ocupado = true
    try {
      const enviar = (): Promise<boolean> =>
        pedirPin(async (pin) => {
          for (const [i, [hacer, paso]] of pasos.entries()) {
            if (!hacer || hechos.includes(i)) continue
            await paso(pin)
            hechos.push(i)
          }
        })
      const listo = await enviar().catch(async (e: unknown) => {
        const van = facturasAtrasadasDe(e)
        if (!van) throw e
        confirmadas = (await atrasadas?.preguntar(van)) ?? false
        return confirmadas && (await enviar())
      })
      if (!listo) {
        if (hechos.length > 0) await recargar()
        return
      }
      if (deRubros) guardados = ids
      await recargar()
      await tick()
      if (!deRubros) base = { ...v }
      ultimo = { panel, estado: 'Guardado.', error: '' }
    } catch (e) {
      if (hechos.length > 0) await recargar()
      ultimo = { panel, estado: '', error: mensajeDe(e) }
    } finally {
      ocupado = false
    }
  }

  async function probar(): Promise<void> {
    if (probando) return
    onResultado({})
    falloPrueba = ''
    arcaCaida = false
    probando = true
    try {
      const r = await fiscal.probar(c.cuit)
      entornoVisto = r.entorno
      probado = horaAR(new Date())
    } catch (e) {
      arcaCaida = e instanceof ErrorApi && (e.codigo === 'arca_no_disponible' || e.codigo === 'sin_conexion')
      falloPrueba = mensajeDe(e)
    } finally {
      probando = false
    }
  }
</script>

{#snippet cargar(texto: string, principal: boolean)}
  {#if abrirCertificado}
    <Boton variante={principal ? 'principal' : 'secundario'} icono={principal ? undefined : 'candado'} onclick={(ev) => abrirCertificado(ev.currentTarget as HTMLElement)}>{texto}</Boton>
  {/if}
{/snippet}

{#snippet probarBoton()}
  <Boton disabled={probando} onclick={() => void probar()}>Probar la conexión</Boton>
{/snippet}

<FacturasAtrasadas bind:this={atrasadas} />

<div class="flex min-h-0 min-w-0 flex-1 flex-col gap-3 overflow-y-auto" data-testid="cuit-ficha">
  <h3 class="sr-only">{c.razonSocial} · CUIT {cuitConGuiones(c.cuit)}</h3>
  <Panel titulo="Conexión con ARCA" class="shrink-0">
    {#if !produccion && (entornoALaVista || !f || probando || falloPrueba)}
      <!-- Donde el cartel de abajo no está, se avisa acá: estas facturas no valen. -->
      <Aviso tipo="atencion" titulo={TEXTO_MODO_PRUEBA} testid="entorno-arca" />
    {:else}
      <span class={entornoALaVista ? 'text-detalle font-semibold text-tinta-suave' : 'sr-only'} data-testid="entorno-arca">{produccion ? 'Producción' : 'Modo prueba'}</span>
    {/if}
    {#if !f}
      <p class="m-0 text-control text-tinta-suave">Sin datos fiscales.</p>
    {:else if probando}
      <p class="m-0 flex items-center gap-2.5 text-control" role="status">
        <span aria-hidden="true" class="size-4 shrink-0 animate-spin rounded-full border-2 border-azul border-r-transparent"></span>Consultando a ARCA…
      </p>
    {:else}
      {#if falloPrueba}
        <Aviso tipo="error" titulo={arcaCaida ? 'ARCA no respondió.' : falloPrueba} texto={arcaCaida ? 'Puede ser internet o que ARCA esté caído. No cambia nada de lo cargado.' : 'No cambia nada de lo cargado.'} rol="alert" accion={{ texto: 'Probar de nuevo', onclick: () => void probar() }} />
      {/if}
      {#if cert?.estado === 'SIN_CERTIFICADO'}
        <Aviso tipo="error" titulo="Falta cargar el certificado de ARCA." texto="Sin certificado este negocio no puede facturar." testid="cuit-aviso-certificado" />
        <p class="m-0 text-detalle text-tinta-suave" data-testid="cuit-certificado">Hacen falta dos archivos: el certificado que te da ARCA y su clave. Los prepara quien te instala el sistema.</p>
        <div>{@render cargar('Cargar el certificado y la clave', true)}</div>
      {:else if cert?.estado === 'VENCIDO'}
        <Aviso tipo="error" titulo="El certificado venció el {vence}." texto="Las facturas de este negocio quedan pendientes hasta que cargues uno nuevo." testid="cuit-aviso-certificado" />
        <div>{@render cargar('Cargar el certificado nuevo', true)}</div>
      {:else if cert?.estado === 'POR_VENCER'}
        <Aviso
          tipo="atencion"
          titulo={cert.diasRestantes <= 0 ? `El certificado vence hoy (${vence}).` : `El certificado vence en ${cert.diasRestantes === 1 ? '1 día' : `${cert.diasRestantes} días`} (${vence}).`}
          texto="Renovalo antes para no dejar de facturar."
          testid="cuit-aviso-certificado"
        />
        <dl class="m-0 rounded-control border border-linea text-control">
          <div class="flex h-7.5 items-center justify-between gap-2 px-2.5"><dt>Certificado</dt><dd class="m-0 font-bold" data-testid="cuit-certificado">Cargado el {cargado}</dd></div>
        </dl>
        <div>{@render cargar('Renovar el certificado', true)}</div>
      {:else}
        {#if faltaPv}
          {#if probado && !falloPrueba}<Aviso tipo="listo" titulo="Conectado con ARCA{produccion ? ', en Producción' : ' en Modo prueba'}." />{/if}
          <Aviso tipo="atencion" titulo="Falta el punto de venta." texto="Sin él, los pagos digitales de este negocio no se facturan." />
          <div class="flex items-end gap-2">
            <Campo class="w-40" rotulo="Punto de venta" inputmode="numeric" bind:value={v.pv} error={errores.puntoVenta} />
          </div>
          <GuardarPanel inactivo={v.pv.trim() === base.pv} deshabilitado={ocupado} {...resultado('arca')} guardar={() => guardar('arca')} />
          <p class="m-0 text-detalle text-tinta-suave">Es el que diste de alta en ARCA como «Factura electrónica – Web services».</p>
        {:else if !produccion}
          {#if !falloPrueba}<Aviso tipo={cartel.tipo} titulo={cartel.titulo} texto={cartel.texto} />{/if}
          <p class="m-0 text-detalle text-tinta-suave" data-testid="cuit-certificado">Pasar a Producción se hace una sola vez, al instalar. Si ves esto en el local, avisá a quien te instaló el sistema.</p>
        {:else if !falloPrueba}
          <Aviso tipo={cartel.tipo} titulo={cartel.titulo} testid="cuit-certificado" texto={cartel.texto} />
        {/if}
        <div class="flex gap-2">{@render probarBoton()}{@render cargar('Cambiar el certificado', false)}</div>
      {/if}
    {/if}
    {#if f && !pvArriba}
      <!-- El punto de venta se edita solo acá (propuesta 0161, punto 24). -->
      <div class="flex items-end gap-2">
        <Campo class="w-40" rotulo="Punto de venta" inputmode="numeric" bind:value={v.pv} error={errores.puntoVenta} />
      </div>
      {#if v.pv !== base.pv}<p class="m-0 text-detalle text-atencion" data-testid="aviso-pv-pendiente">Antes de cambiar el punto de venta, resolvé las facturas pendientes.</p>{/if}
      <GuardarPanel inactivo={v.pv === base.pv} deshabilitado={ocupado} {...resultado('arca')} guardar={() => guardar('arca')} />
    {/if}
  </Panel>

  <Panel titulo="Tope y proyección" class="shrink-0" testid="cuit-tope">
    {#if tope && tope.topeAnualCentavos !== null}
      <p class="m-0 flex flex-wrap items-baseline gap-2" data-testid="tope-facturado">
        <b class="text-cifra font-black">{formatearPantalla(tope.facturadoCentavos)}</b>
        <span class="text-control text-tinta-suave"
          >facturado en los últimos 12 meses, de {formatearPantalla(tope.topeAnualCentavos)}{tope.enTramiteCentavos > 0 ? ` (más ${formatearPantalla(tope.enTramiteCentavos)} en trámite)` : ''}</span
        >
      </p>
      <p class="m-0 flex flex-wrap gap-x-4.5 text-control" data-testid="tope-desglose">
        <span>Facturado acá <b>{formatearPantalla(tope.facturadoSistemaCentavos)}</b></span>
        <span>Facturado afuera <b>{formatearPantalla(tope.facturadoAfueraCentavos)}</b></span>
      </p>
      {#if barra !== null}
        <div class="h-3 overflow-hidden rounded-control border border-linea bg-fondo" role="img" aria-label="Va por el {barra} % del tope">
          <div class="h-full {colorBarra}" style:width="{barra}%"></div>
        </div>
      {/if}
    {/if}
    <p class="m-0 flex flex-wrap items-center gap-x-2 text-control" data-testid="tope-proyeccion">
      {#if alerta}<Estado tono="atencion" texto={proyeccion} class="whitespace-normal" />{:else}<span>{proyeccion}</span>{/if}
      {#if tope?.proyeccion.tipo === 'meses'}<span class="text-tinta-suave">Si alternás de cuenta, cambia.</span>{/if}
    </p>
    {#if f}
      <div class="grid grid-cols-3 items-start gap-2">
        <ListaElegir rotulo="Categoría" bind:value={v.cat} error={errores.categoria}>
          <option value="">Sin elegir</option>
          {#each CATEGORIAS as cat (cat)}<option value={cat}>{cat}</option>{/each}
        </ListaElegir>
      </div>
    {/if}
    <p class="m-0 text-detalle text-tinta-suave" data-testid="tope-aclaracion">
      Avisa al llegar al 80 % y al 95 % del tope. {topeDni ? `En una venta de ${formatearPantalla(topeDni)} o más se pide el DNI. ` : ''}Mide lo facturado, no los ingresos brutos que usa ARCA para recategorizar.
    </p>
    {#if f}<GuardarPanel inactivo={!cambioTope} deshabilitado={ocupado} {...resultado('tope')} guardar={() => guardar('tope')} />{/if}
  </Panel>

  {#if f}
    <Panel titulo="Datos que salen en la factura" class="shrink-0">
      <div class="grid grid-cols-[1.4fr_1.6fr] items-start gap-2">
        <Campo rotulo="Razón social" bind:value={v.razon} error={errores.razon} />
        <Campo rotulo="Domicilio fiscal" bind:value={v.domicilio} error={errores.domicilio} />
      </div>
      <div class="grid grid-cols-3 items-start gap-2">
        <Campo rotulo="Ingresos Brutos" bind:value={v.iibb} error={errores.iibb} />
        <Campo rotulo="Inicio de actividades" placeholder="dd/mm/aaaa" inputmode="numeric" bind:value={v.inicio} error={errores.inicioActividades} />
        <ListaElegir rotulo="Condición" value="monotributo" disabled>
          <option value="monotributo">Responsable Monotributo</option>
        </ListaElegir>
      </div>
      <GuardarPanel inactivo={!cambioFactura} deshabilitado={ocupado} {...resultado('factura')} guardar={() => guardar('factura')} />
    </Panel>
  {/if}

  <Panel titulo="Rubros que factura" class="shrink-0">
    {#if rubrosCargados && guardados.length === 0}
      <span class="sr-only" data-testid="aviso-sin-rubros">Sin rubros cargados: se pueden facturar todos los rubros.</span>
    {/if}
    <div class="flex flex-wrap gap-x-4.5" data-testid="lista-rubros">
      {#each listaRubros as r (r.id)}
        <Casilla
          class="min-h-7"
          texto={r.nombre}
          checked={marcados.includes(r.id)}
          disabled={ocupado}
          onchange={(on) => (marcados = on ? [...marcados, r.id] : marcados.filter((x) => x !== r.id))}
        />
      {/each}
    </div>
    {#if rubrosCargados && guardados.length > 0 && marcados.length === 0}
      <p class="m-0 text-detalle font-semibold text-error" role="alert">Marcá al menos un rubro.</p>
    {/if}
    <p class="m-0 text-detalle text-tinta-suave">Un ticket con un rubro sin marcar avisa al cobrar con esta cuenta. Sin ninguno marcado, factura todos.</p>
    <GuardarPanel inactivo={!rubrosCambiados} deshabilitado={ocupado} {...resultado('rubros')} guardar={() => guardar('rubros')} />
  </Panel>
  <FacturadoAfuera cuit={c.cuit} onCambiado={() => onTopeCambiado?.()} {onResultado} />
  {#if pie}{@render pie()}{/if}
</div>
