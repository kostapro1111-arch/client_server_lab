export class UpdateMedicineDto {
  readonly title?: string;
  readonly price?: number;
  readonly dosageMg?: number;
  readonly isPrescriptionRequired?: boolean;
  readonly expirationDate?: string;
}
