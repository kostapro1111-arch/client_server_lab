import { Module } from '@nestjs/common';
import { SharedModule } from '../shared/shared.module';
import { MedicinesController } from './medicines.controller';
import { MedicinesService } from './medicines.service';

@Module({
  imports: [SharedModule],
  controllers: [MedicinesController],
  providers: [MedicinesService],
  exports: [MedicinesService], // доступний для OrdersModule
})
export class MedicinesModule {}
