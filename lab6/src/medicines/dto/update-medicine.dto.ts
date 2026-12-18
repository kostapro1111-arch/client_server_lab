import {
  IsBoolean,
  IsDateString,
  IsNotEmpty,
  IsNumber,
  IsOptional,
  IsPositive,
  IsString,
  MaxLength,
} from 'class-validator';

// Усі поля опціональні, але якщо передані — правила ті самі, що й при створенні
export class UpdateMedicineDto {
  @IsOptional()
  @IsString()
  @IsNotEmpty()
  @MaxLength(100)
  readonly title?: string;

  @IsOptional()
  @IsNumber({ maxDecimalPlaces: 2 })
  @IsPositive()
  readonly price?: number;

  @IsOptional()
  @IsNumber()
  @IsPositive()
  readonly dosageMg?: number;

  @IsOptional()
  @IsBoolean()
  readonly isPrescriptionRequired?: boolean;

  @IsOptional()
  @IsDateString()
  readonly expirationDate?: string;
}
