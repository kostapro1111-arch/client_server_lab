import { Module } from '@nestjs/common';
import { AppController } from './app.controller';
import { AppService } from './app.service';
import { MedicinesController } from './medicines/medicines.controller';
import { MedicinesService } from './medicines/medicines.service';

@Module({
  imports: [],
  controllers: [AppController, MedicinesController],
  providers: [AppService, MedicinesService],
})
export class AppModule {}
