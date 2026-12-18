import { BadRequestException, Injectable, NotFoundException } from '@nestjs/common';
import { randomUUID } from 'node:crypto';
import { CreateMedicineDto } from './dto/create-medicine.dto';
import { UpdateMedicineDto } from './dto/update-medicine.dto';
import { Medicine } from './medicine.entity';

@Injectable()
export class MedicinesService {
  private items: Medicine[] = [
    {
      id: '1',
      title: 'Парацетамол',
      price: 85,
      dosageMg: 500,
      isPrescriptionRequired: false,
      expirationDate: '2028-05-31',
    },
    {
      id: '2',
      title: 'Амоксицилін',
      price: 190,
      dosageMg: 250,
      isPrescriptionRequired: true,
      expirationDate: '2027-11-30',
    },
    {
      id: '3',
      title: 'Ібупрофен',
      price: 120,
      dosageMg: 400,
      isPrescriptionRequired: false,
      expirationDate: '2028-02-15',
    },
  ];

  findAll(search?: string, limit?: string): Medicine[] {
    let result = this.items;

    if (search !== undefined && search.trim() !== '') {
      const needle = search.trim().toLowerCase();
      result = result.filter((m) => m.title.toLowerCase().includes(needle));
    }

    if (limit !== undefined) {
      const parsed = Number(limit);
      if (!Number.isInteger(parsed) || parsed < 0) {
        throw new BadRequestException(
          'Параметр limit має бути невід’ємним цілим числом',
        );
      }
      result = result.slice(0, parsed);
    }

    return result;
  }

  findOne(id: string): Medicine {
    const medicine = this.items.find((m) => m.id === id);
    if (!medicine) {
      throw new NotFoundException(`Сутність з ID ${id} не знайдена`);
    }
    return medicine;
  }

  create(dto: CreateMedicineDto): Medicine {
    const medicine: Medicine = { id: randomUUID(), ...dto };
    this.items.push(medicine);
    return medicine;
  }

  update(id: string, dto: UpdateMedicineDto): Medicine {
    const medicine = this.findOne(id); // кине 404, якщо не знайдено
    // оновлюємо лише передані поля (undefined ігноруємо)
    const changes = Object.fromEntries(
      Object.entries(dto).filter(([, value]) => value !== undefined),
    );
    Object.assign(medicine, changes);
    return medicine;
  }

  remove(id: string): void {
    const index = this.items.findIndex((m) => m.id === id);
    if (index === -1) {
      throw new NotFoundException(`Сутність з ID ${id} не знайдена`);
    }
    this.items.splice(index, 1);
  }
}
