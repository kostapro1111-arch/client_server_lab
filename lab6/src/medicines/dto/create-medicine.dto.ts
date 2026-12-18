import {
  IsBoolean,
  IsDateString,
  IsNotEmpty,
  IsNumber,
  IsPositive,
  IsString,
  MaxLength,
} from 'class-validator';

export class CreateMedicineDto {
  @IsString()
  @IsNotEmpty()
  @MaxLength(100)
  readonly title: string;

  @IsNumber({ maxDecimalPlaces: 2 })
  @IsPositive()
  readonly price: number;

  @IsNumber()
  @IsPositive()
  readonly dosageMg: number;

  @IsBoolean()
  readonly isPrescriptionRequired: boolean;

  @IsDateString() // формат ISO 8601, напр. 2028-09-30
  readonly expirationDate: string;
}
