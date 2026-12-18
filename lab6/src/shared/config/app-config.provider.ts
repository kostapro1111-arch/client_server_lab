import type { Provider } from '@nestjs/common';

export const STORE_CONFIG = 'STORE_CONFIG';

export interface StoreConfig {
  storeName: string;
  defaultCurrency: string;
  taxPercent: number;
}

// useValue: готовий статичний об'єкт під рядковим токеном
export const StoreConfigProvider: Provider = {
  provide: STORE_CONFIG,
  useValue: {
    storeName: 'Онлайн-аптека',
    defaultCurrency: 'UAH',
    taxPercent: 20,
  } satisfies StoreConfig,
};
