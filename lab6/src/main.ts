import { ValidationPipe } from '@nestjs/common';
import { NestFactory } from '@nestjs/core';
import { AppModule } from './app.module';
import { GlobalExceptionFilter } from './common/filters/http-exception.filter';
import { TimingInterceptor } from './common/interceptors/timing.interceptor';
import { TrimPipe } from './common/pipes/trim.pipe';

async function bootstrap() {
  const app = await NestFactory.create(AppModule);

  // порядок важливий: спочатку TrimPipe чистить рядки, потім ValidationPipe валідує
  app.useGlobalPipes(
    new TrimPipe(),
    new ValidationPipe({
      whitelist: true, // прибирає поля, яких немає в DTO
      forbidNonWhitelisted: true, // замість мовчазного прибирання -> 400
      transform: true, // plain-об'єкт -> екземпляр DTO, рядки -> числа за типами
    }),
  );
  app.useGlobalFilters(new GlobalExceptionFilter());
  app.useGlobalInterceptors(new TimingInterceptor());

  await app.listen(process.env.PORT ?? 3000);
}
bootstrap();
