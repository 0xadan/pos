// Lo que la app del celular guarda en el teléfono. Con el almacenamiento bloqueado, los avisos y las cuentas siguen con
// lo de la memoria. Lo que hay que saber antes de cobrar (`almacenDeCobro`) no: si no se puede guardar, falla.

type Almacen = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>

export function crearAlmacenes(donde: () => Almacen = () => localStorage): { almacen: Almacen; almacenDeCobro: Almacen } {
  const callado = <T>(hacer: () => T, si: T): T => {
    try {
      return hacer()
    } catch {
      return si
    }
  }
  const almacenDeCobro: Almacen = {
    getItem: (k) => callado(() => donde().getItem(k), null),
    setItem: (k, v) => donde().setItem(k, v),
    removeItem: (k) => callado(() => donde().removeItem(k), undefined),
  }
  const almacen: Almacen = { ...almacenDeCobro, setItem: (k, v) => callado(() => donde().setItem(k, v), undefined) }
  return { almacen, almacenDeCobro }
}
