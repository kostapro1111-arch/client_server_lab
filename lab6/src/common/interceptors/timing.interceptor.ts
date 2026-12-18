import {
  CallHandler,
  ExecutionContext,
  Injectable,
  Logger,
  NestInterceptor,
} from '@nestjs/common';
import type { Request, Response } from 'express';
import { Observable, tap } from 'rxjs';

@Injectable()
export class TimingInterceptor implements NestInterceptor {
  private readonly logger = new Logger('TIMING');

  intercept(context: ExecutionContext, next: CallHandler): Observable<unknown> {
    const http = context.switchToHttp();
    const request = http.getRequest<Request>();
    const response = http.getResponse<Response>();
    const start = performance.now();

    const finish = (): void => {
      const elapsed = (performance.now() - start).toFixed(2);
      // tap не змінює тіло відповіді: лише додає заголовок і пише лог
      response.setHeader('X-Response-Time', `${elapsed}ms`);
      this.logger.log(`Маршрут ${request.method} ${request.url} виконано за ${elapsed}ms`);
    };

    return next.handle().pipe(tap({ next: finish, error: finish }));
  }
}
