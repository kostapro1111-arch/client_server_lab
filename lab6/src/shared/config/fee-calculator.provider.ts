import type { Provider } from '@nestjs/common';
import { STORE_CONFIG } from './app-config.provider';
import type { StoreConfig } from './app-config.provider';

export const FEE_CALCULATOR = 'FEE_CALCULATOR';

export interface FeeCalculator {
  calculateTax(amount: number): number;
}

// useFactory: значення створюється функцією, яка отримує STORE_CONFIG через inject
export const FeeCalculatorProvider: Provider = {
  provide: FEE_CALCULATOR,
  useFactory: (config: StoreConfig): FeeCalculator => ({
    calculateTax(amount: number): number {
      return Math.round(amount * (config.taxPercent / 100) * 100) / 100;
    },
  }),
  inject: [STORE_CONFIG],
};
