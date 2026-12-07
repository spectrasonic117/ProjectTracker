const SERVICE = 'github.com/spectrasonic117/ProjectTracker/internal/desktop.Service';

type DesktopMethods = {
  Ping: [args: [connectionString: string], result: void];
  Load: [args: [connectionString: string], result: string | null];
  Save: [args: [connectionString: string, snapshot: string], result: void];
  ExportBackup: [args: [snapshot: string, fileName: string], result: void];
  ImportBackup: [args: [], result: string | null];
};

export function isDesktop(): boolean {
  return typeof window !== 'undefined' && !!(window as Window & { _wails?: { invoke?: unknown } })._wails?.invoke;
}

export async function desktopCall<M extends keyof DesktopMethods>(
  method: M,
  ...args: DesktopMethods[M][0]
): Promise<DesktopMethods[M][1]> {
  if (!isDesktop()) throw new Error('Esta función solo está disponible en la app de escritorio.');
  const { Call } = await import('@wailsio/runtime');
  return Call.ByName(`${SERVICE}.${method}`, ...args);
}
