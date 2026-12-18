import { Type } from 'class-transformer';
import { IsInt, IsOptional, IsString, Min } from 'class-validator';

export class FindMedicinesQueryDto {
  @IsOptional()
  @IsString()
  readonly search?: string;

  // query-параметри завжди приходять рядками: @Type перетворює "5" -> 5
  @IsOptional()
  @Type(() => Number)
  @IsInt()
  @Min(0)
  readonly limit?: number;
}
