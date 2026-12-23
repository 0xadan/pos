<script lang="ts">
  // Ficha de un CUIT (lienzo 00f4: CuitFichaPanel; Facturación y tope y Tope anual): cabecera con el nombre, «⋯» y «Guardar»
  // (inactivo hasta que cambiás los datos), aviso del certificado, tope anual con su barra, [topes por categoría en
  // la pantalla de topes], «Datos para la factura» editables y «Conexión con ARCA». Guardar pide el PIN del Dueño (RN-21)
  // y usa el mismo pedido de siempre (`fiscal.guardarDatos`); el certificado nuevo se carga en su modal.
  import type { Snippet } from 'svelte'
  import { untrack } from 'svelte'
  import { anchoBarra, cuitConGuiones } from '../../lib/conciliacionVista'
  import { insigniaTope } from '../../lib/configuracionVista'
  import { formatearPantalla } from '../../lib/dinero'
  import type { CuitMonotributo } from '../../lib/cuentasApi'
  import type { CuitFiscal, crearClienteFiscal } from '../../lib/fiscalApi'
  import { validarFormFiscal } from '../../lib/fiscalVista'
  import type { CuitTope } from '../../lib/topeApi'
  import { textoProyeccion } from '../../lib/topeVista'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import MenuMas, { type ItemMenuMas } from '../gestion/MenuMas.svelte'
  import PanelFicha from '../gestion/PanelFicha.svelte'
  import BotonGuardar from './BotonGuardar.svelte'
  import { GUARDADO, mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'

  let {
    c,
    f,
    tope,
    aclaracion = '',
    entorno = '',
    fiscal,
    pedirPin,
    recargar,
    items,
    abrirCertificado,
    topes,
  }: {
    c: CuitMonotributo
    f?: CuitFiscal
    tope: CuitTope | null
    aclaracion?: string
    entorno?: string
    fiscal: ReturnType<typeof crearClienteFiscal>
    pedirPin: PedirPin
    recargar: () => Promise<void>
    items: ItemMenuMas[]
    abrirCertificado?: (origen: HTMLElement) => void
    /** Pantalla de topes: el bloque «Topes por categoría» va entre el tope anual y los datos. */
    topes?: Snippet
  } = $props()

  const inicial = () => ({
    domicilio: f?.domicilio ?? '',
    inicio: f?.inicioActividades ?? '',
    iibb: f?.iibb ?? '',
    pv: f?.puntoVenta == null ? '' : String(f.puntoVenta),
    cat: f?.categoria ?? '',
  })
  let base = $state(untrack(inicial))
  let v = $state(untrack(inicial))
  const cambio = $derived(v.domicilio !== base.domicilio || v.inicio !== base.inicio || v.iibb !== base.iibb || v.pv !== base.pv || v.cat !== base.cat)
  let errores = $state<Record<string, string>>({})
  let estado = $state('')
  let error = $state('')
  let ocupado = $state(false)
  let entornoVisto = $state('')

  const fecha = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', day: '2-digit', month: '2-digit', year: 'numeric' })
  const cert = $derived(f?.certificado)
  const aviso = $derived.by(() => {
    if (!cert) return ''
    if (cert.estado === 'VENCIDO') return 'El certificado de ARCA está vencido.'
    if (cert.estado === 'SIN_CERTIFICADO') return 'Todavía no hay un certificado de ARCA.'
    if (cert.estado === 'POR_VENCER') return cert.diasRestantes <= 0 ? 'El certificado de ARCA vence hoy.' : `El certificado de ARCA vence en ${cert.diasRestantes === 1 ? '1 día' : `${cert.diasRestantes} días`}.`
    return ''
  })
  const textoCert = $derived.by(() => {
    if (!cert) return ''
    if (cert.estado === 'SIN_CERTIFICADO') return 'Sin certificado.'
    if (cert.estado === 'VENCIDO') return 'Certificado vencido.'
    return `Certificado al día${cert.vence ? `, vence el ${fecha.format(new Date(cert.vence))}` : ''}.`
  })
  const modo = $derived((entornoVisto || entorno) === 'produccion' ? 'Producción' : 'Modo prueba')

  const ins = $derived(tope === null ? null : insigniaTope(tope.nivel, tope.porcentajePB))
  const conEspacio = (t: string): string => t.replace(/(\d)%/, '$1 %')
  const barra = $derived(tope === null || tope.topeAnualCentavos === null ? null : anchoBarra(tope.porcentajePB))
  const textoTope = $derived(
    tope === null || tope.topeAnualCentavos === null
      ? ''
      : `${formatearPantalla(tope.facturadoCentavos)} de ${formatearPantalla(tope.topeAnualCentavos)} en los últimos 12 meses${tope.enTramiteCentavos > 0 ? ` (más ${formatearPantalla(tope.enTramiteCentavos)} en trámite)` : ''}`,
  )

  async function guardarDatos(): Promise<void> {
    if (ocupado || !f) return
    estado = ''
    error = ''
    errores = {}
    const r = validarFormFiscal({ domicilio: v.domicilio, inicioActividades: v.inicio, iibb: v.iibb, puntoVenta: v.pv, categoria: v.cat })
    if (!r.ok) {
      errores = r.errores
      return
    }
    const d = r.datos
    ocupado = true
    try {
      if (!(await pedirPin((pin) => fiscal.guardarDatos(c.cuit, d, pin)))) return
      await recargar()
      base = { ...v }
      estado = GUARDADO
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }

  async function probar(): Promise<void> {
    if (ocupado) return
    estado = ''
    error = ''
    ocupado = true
    try {
      const r = await fiscal.probar(c.cuit)
      entornoVisto = r.entorno
      estado = `Conexión con ARCA lista. Vence ${new Date(r.vence).toLocaleString('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', dateStyle: 'short', timeStyle: 'short' })}.`
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }
</script>

<PanelFicha
  etiqueta="Ficha del CUIT"
  titulo={c.razonSocial}
  idTitulo="titulo-ficha-cuit"
  sub="CUIT {cuitConGuiones(c.cuit)}{f?.categoria ? ` · Monotributo, categoría ${f.categoria}` : ''}"
  testid="cuit-ficha"
>
  {#snippet acciones()}
    <MenuMas soloIcono texto="Más acciones: rubros habilitados, dar de baja" testid="cuit-menu" {items} />
    <BotonGuardar inactivo={!cambio || !f} deshabilitado={ocupado} onclick={() => void guardarDatos()} etiqueta="Guardar datos · PIN" testid="cuit-guardar" />
  {/snippet}
  <div class="flex flex-col gap-[0.875em] px-[1.125em] py-[0.875em]">
    <Resultado {estado} {error} />
    {#if aviso && f}
      <div class="flex items-center gap-[0.625em] rounded-[0.75em] border border-aviso bg-aviso-fondo py-[0.5em] pr-[0.5em] pl-[0.75em] text-aviso-texto" role="status" data-testid="cuit-aviso-certificado">
        <b class="min-w-0 flex-1 text-[0.9375em]">{aviso}</b>
        {#if abrirCertificado}<button type="button" class="boton-gestion !border-current !font-bold !text-current" onclick={(ev) => abrirCertificado(ev.currentTarget)}>{cert?.estado === 'SIN_CERTIFICADO' ? 'Cargar certificado' : 'Cargar el nuevo'}</button>{/if}
      </div>
    {/if}
    {#if f}
    <div class="flex items-center gap-[0.75em] rounded-[0.75em] border border-borde-fuerte px-[0.875em] py-[0.75em]">
      <span class="min-w-0 flex-1">
        <b class="block text-[0.9375em]">Conexión con ARCA</b>
        <span class="text-[0.875em] text-tinta-2" data-testid="cuit-certificado">{textoCert}</span>
      </span>
      <Insignia tono="neutra" texto={modo} testid="entorno-arca" />
      {#if abrirCertificado && !aviso}<button type="button" class="boton-gestion" onclick={(ev) => abrirCertificado(ev.currentTarget)}>Cargar certificado</button>{/if}
      <button type="button" class="boton-gestion" disabled={ocupado} onclick={() => void probar()}>Probar conexión</button>
    </div>
    {/if}
    <div class="flex flex-col gap-[0.375em] rounded-[0.75em] bg-fondo px-[0.875em] py-[0.75em]" data-testid="cuit-tope">
      <div class="flex items-center gap-[0.625em]">
        <b class="flex-1 text-[0.9375em]">Tope anual</b>
        {#if ins}<span data-testid="tope-porcentaje"><Insignia tono={ins.tono} texto={conEspacio(ins.texto)} /></span>{/if}
      </div>
      {#if barra !== null}
        <div class="h-[0.75em] overflow-hidden rounded-[0.25em] bg-superficie-2" role="img" aria-label="Va por el {barra} % del tope">
          <div class="h-full bg-marca" style:width="{barra}%"></div>
        </div>
        <span class="text-[0.875em] text-tinta-2 tabular-nums" data-testid="tope-facturado">{textoTope}</span>
        {#if tope && tope.proyeccion.tipo === 'meses'}
          <b class="text-[0.875em] text-aviso-texto" data-testid="tope-proyeccion">{textoProyeccion(tope.proyeccion)}.</b>
        {/if}
      {:else}
        <span class="text-[0.875em] text-tinta-2" data-testid="tope-proyeccion">{tope ? textoProyeccion(tope.proyeccion) : 'Todavía no hay un tope cargado para este CUIT.'}</span>
      {/if}
      {#if aclaracion}<p class="m-0 text-[0.8125em] text-tinta-2" data-testid="tope-aclaracion">{aclaracion}</p>{/if}
    </div>
    {#if topes}{@render topes()}{/if}
    {#if f}
      <section class="flex flex-col gap-[0.5em]" aria-labelledby="titulo-datos-factura">
        <h3 id="titulo-datos-factura" class="etiqueta-campo m-0">Datos para la factura</h3>
        <div class="grid grid-cols-12 gap-x-[0.75em] gap-y-[0.625em]">
          <div class="col-span-7">
            <CampoGestion etiqueta="Domicilio" para="fiscal-domicilio" error={errores.domicilio}>
              <input id="fiscal-domicilio" class="campo-gestion h-[2.8235em]" bind:value={v.domicilio} aria-invalid={errores.domicilio ? 'true' : undefined} />
            </CampoGestion>
          </div>
          <div class="col-span-5"><CampoGestion etiqueta="Inicio de actividades" para="fiscal-inicio" error={errores.inicioActividades}>
            <input id="fiscal-inicio" class="campo-gestion h-[2.8235em]" placeholder="AAAA-MM-DD" bind:value={v.inicio} aria-invalid={errores.inicioActividades ? 'true' : undefined} />
          </CampoGestion></div>
          <div class="col-span-5"><CampoGestion etiqueta="Ingresos brutos" para="fiscal-iibb" error={errores.iibb}>
            <input id="fiscal-iibb" class="campo-gestion h-[2.8235em]" bind:value={v.iibb} aria-invalid={errores.iibb ? 'true' : undefined} />
          </CampoGestion></div>
          <div class="col-span-4"><CampoGestion etiqueta="Punto de venta" para="fiscal-pv" error={errores.puntoVenta}>
            <input id="fiscal-pv" class="campo-gestion h-[2.8235em]" inputmode="numeric" bind:value={v.pv} aria-invalid={errores.puntoVenta ? 'true' : undefined} />
          </CampoGestion></div>
          <div class="col-span-3"><CampoGestion etiqueta="Categoría" para="fiscal-categoria" error={errores.categoria}>
            <input id="fiscal-categoria" class="campo-gestion h-[2.8235em]" maxlength="1" bind:value={v.cat} aria-invalid={errores.categoria ? 'true' : undefined} />
          </CampoGestion></div>
        </div>
        <p class="m-0 text-[0.8125em] text-tinta-2" data-testid="aviso-pv-pendiente">Antes de cambiar el punto de venta, resolvé las facturas pendientes.</p>
      </section>
    {/if}
  </div>
</PanelFicha>
