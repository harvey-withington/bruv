/** Whether the device's main pointer is a finger: a phone or a tablet, not a laptop that merely has a touch screen. */
export function touchScreen(): boolean {
  return typeof matchMedia === 'function' && matchMedia('(pointer: coarse)').matches
}
