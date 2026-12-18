export class MedicineEntity {
  id: string;
  title: string;
  slug: string;
  price: number;
  dosageMg: number;
  isPrescriptionRequired: boolean;
  expirationDate: string;
}
