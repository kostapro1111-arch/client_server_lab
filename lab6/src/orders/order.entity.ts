export class OrderEntity {
  orderId: string;
  productId: string;
  productTitle: string;
  productSlug: string;
  customerEmail: string;
  unitPrice: number;
  quantity: number;
  subtotal: number;
  taxAmount: number;
  total: number;
  currency: string;
  status: 'confirmed';
  createdAt: string;
}
