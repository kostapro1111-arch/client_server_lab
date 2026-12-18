import { Injectable } from '@nestjs/common';

// Українська транслітерація (спрощена, за мотивами постанови КМУ № 55)
const UA_TO_LATIN: Record<string, string> = {
  а: 'a', б: 'b', в: 'v', г: 'h', ґ: 'g', д: 'd', е: 'e', є: 'ie',
  ж: 'zh', з: 'z', и: 'y', і: 'i', ї: 'i', й: 'i', к: 'k', л: 'l',
  м: 'm', н: 'n', о: 'o', п: 'p', р: 'r', с: 's', т: 't', у: 'u',
  ф: 'f', х: 'kh', ц: 'ts', ч: 'ch', ш: 'sh', щ: 'shch', ь: '',
  ю: 'iu', я: 'ia',
};

@Injectable()
export class SlugService {
  /** "Pro Laptop 16" -> "pro-laptop-16", "Парацетамол Форте" -> "paratsetamol-forte" */
  generateSlug(title: string): string {
    return title
      .toLowerCase()
      .replace(/[\u0400-\u04FF]/g, (ch) => UA_TO_LATIN[ch] ?? '')
      .replace(/['’ʼ`]/g, '') // апостроф просто прибираємо
      .replace(/[^a-z0-9]+/g, '-') // усе інше -> дефіс
      .replace(/^-+|-+$/g, ''); // обрізаємо дефіси по краях
  }
}
