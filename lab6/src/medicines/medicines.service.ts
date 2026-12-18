import {
  Injectable,
  Logger,
  NotFoundException,
  OnModuleInit,
} from '@nestjs/common';
import { randomUUID } from 'node:crypto';
import { SlugService } from '../shared/slug/slug.service';
import { CreateMedicineDto } from './dto/create-medicine.dto';
import { UpdateMedicineDto } from './dto/update-medicine.dto';
import { MedicineEntity } from './medicine.entity';

@Injectable()
export class MedicinesService implements OnModuleInit {
  private readonly logger = new Logger(MedicinesService.name);
  private items: MedicineEntity[] = [];

  constructor(private readonly slugService: SlugService) {}

  onModuleInit(): void {
    this.items.push(
      {
        id: '1',
        title: 'Парацетамол',
        slug: this.slugService.generateSlug('Парацетамол'),
        price: 85,
        dosageMg: 500,
        isPrescriptionRequired: false,
        expirationDate: '2028-05-31',
      },
      {
        id: '2',
        title: 'Амоксицилін',
        slug: this.slugService.generateSlug('Амоксицилін'),
        price: 190,
        dosageMg: 250,
        isPrescriptionRequired: true,
        expirationDate: '2027-11-30',
      },
    );
    this.logger.log(
      'Ініціалізація модуля завершена. Завантажено початкові тестові дані.',
    );
  }

  findAll(search?: string, limit?: number): MedicineEntity[] {
    let result = this.items;

    if (search !== undefined && search.trim() !== '') {
      const needle = search.trim().toLowerCase();
      result = result.filter((m) => m.title.toLowerCase().includes(needle));
    }

    if (limit !== undefined) {
      result = result.slice(0, limit); // limit уже number і проходить перевірку у DTO
    }

    return result;
  }

  findOne(id: string): MedicineEntity {
    const medicine = this.items.find((m) => m.id === id);
    if (!medicine) {
      throw new NotFoundException(`Сутність з ID ${id} не знайдена`);
    }
    return medicine;
  }

  create(dto: CreateMedicineDto): MedicineEntity {
    const medicine: MedicineEntity = {
      id: randomUUID(),
      slug: this.slugService.generateSlug(dto.title),
      ...dto,
    };
    this.items.push(medicine);
    return medicine;
  }

  update(id: string, dto: UpdateMedicineDto): MedicineEntity {
    const medicine = this.findOne(id);
    const changes = Object.fromEntries(
      Object.entries(dto).filter(([, value]) => value !== undefined),
    );
    Object.assign(medicine, changes);
    if (dto.title !== undefined) {
      medicine.slug = this.slugService.generateSlug(dto.title); // slug слідує за назвою
    }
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
