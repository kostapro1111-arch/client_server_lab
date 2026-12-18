import {
  Body,
  Controller,
  Delete,
  Get,
  Header,
  HttpCode,
  HttpStatus,
  Logger,
  Param,
  Patch,
  Post,
  Query,
} from '@nestjs/common';
import { CreateMedicineDto } from './dto/create-medicine.dto';
import { FindMedicinesQueryDto } from './dto/find-medicines-query.dto';
import { UpdateMedicineDto } from './dto/update-medicine.dto';
import { MedicineEntity } from './medicine.entity';
import { MedicinesService } from './medicines.service';

@Controller('medicines')
export class MedicinesController {
  private readonly logger = new Logger(MedicinesController.name);

  constructor(private readonly medicinesService: MedicinesService) {}

  @Get()
  @Header('X-API-Version', '1.0')
  @Header('X-Service-Status', 'operational')
  findAll(@Query() query: FindMedicinesQueryDto): MedicineEntity[] {
    if (query.limit !== undefined) {
      // підтвердження transform: true -> рядок із URL уже став числом
      this.logger.log(`limit = ${query.limit} (typeof: ${typeof query.limit})`);
    }
    return this.medicinesService.findAll(query.search, query.limit);
  }

  @Get(':id')
  findOne(@Param('id') id: string): MedicineEntity {
    return this.medicinesService.findOne(id);
  }

  @Post()
  @HttpCode(HttpStatus.CREATED)
  create(@Body() createDto: CreateMedicineDto): MedicineEntity {
    return this.medicinesService.create(createDto);
  }

  @Patch(':id')
  update(
    @Param('id') id: string,
    @Body() updateDto: UpdateMedicineDto,
  ): MedicineEntity {
    return this.medicinesService.update(id, updateDto);
  }

  @Delete(':id')
  @HttpCode(HttpStatus.NO_CONTENT)
  remove(@Param('id') id: string): void {
    this.medicinesService.remove(id);
  }
}
