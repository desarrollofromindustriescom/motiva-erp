import { CurrencyPipe, DatePipe, NgTemplateOutlet } from '@angular/common';
import { Component, computed, inject, output, OutputEmitterRef, Signal } from '@angular/core';
import { TranslatePipe } from '@ngx-translate/core';
import { PaginatorModule, PaginatorState } from 'primeng/paginator';
import { TableModule } from 'primeng/table';
import { Investment } from '../../../../../../../../interfaces/investment';
import { compactFolio } from '../../../../../../../data/repository/cash-balance.repository';
import { DASHBOARD_I18N_KEYS } from '../../../../../../../data/repository/dashboard.repository';
import {
   INVESTMENT_STATUS_COLORS,
   INVESTMENTS_I18N_KEYS,
   termLabel,
} from '../../../../../../../data/repository/investments.repository';
import { InvestorPanelService } from '../../../../../../../data/services/investor-panel.service';

/**
 * Active investments of the investor on its panel, with the button to see the detail
 */
@Component({
   selector: 'fi-investor-investments-table-component',
   imports: [NgTemplateOutlet, CurrencyPipe, DatePipe, TranslatePipe, TableModule, PaginatorModule],
   template: `
      @let investments = $investments();
      @let loading = $loading();

      <ng-template
         #rowActions
         let-investment
      >
         <div class="flex w-full items-center justify-end max-sm:justify-start">
            <button
               class="bg-second hover:bg-second-light focus:bg-second-light flex cursor-pointer items-center justify-center rounded-md px-2.5 py-1 text-sm whitespace-nowrap text-white transition-all"
               type="button"
               (click)="$details.emit(investment)"
            >
               {{ I18N.TOOLTIP_DETAILS | translate }}
            </button>
         </div>
      </ng-template>

      <section class="flex w-full flex-col gap-2 rounded-2xl border border-slate-500 p-3 sm:p-4">
         <h2 class="text-second text-xl font-medium sm:text-2xl">{{ DASHBOARD.INVESTMENTS_TITLE | translate }}</h2>

         <div class="w-full overflow-x-auto">
            <p-table
               class="block w-full max-sm:[&_td]:px-1.5! max-sm:[&_th]:px-1.5!"
               [value]="investments"
               [loading]="loading"
            >
               <ng-template #header>
                  <tr>
                     <th>{{ I18N.HEAD_FOLIO | translate }}</th>
                     <th class="text-right!">{{ I18N.HEAD_INITIAL | translate }}</th>
                     <th class="text-right! max-sm:hidden">{{ I18N.HEAD_CURRENT | translate }}</th>
                     <th class="max-md:hidden">{{ I18N.HEAD_OPENED | translate }}</th>
                     <th class="max-sm:hidden">{{ I18N.HEAD_TERM | translate }}</th>
                     <th>{{ I18N.HEAD_STATUS | translate }}</th>
                     <th class="max-sm:hidden"></th>
                  </tr>
               </ng-template>
               <ng-template
                  #body
                  let-investment
               >
                  <tr class="max-sm:[&>td]:border-b-0!">
                     <td class="whitespace-nowrap">{{ folio(investment) }}</td>
                     <td class="text-right! whitespace-nowrap text-green-600">
                        {{ investment.initial_amount | currency }}
                     </td>
                     <td class="text-right! whitespace-nowrap text-green-600 max-sm:hidden">
                        {{ investment.current_amount | currency }}
                     </td>
                     <td class="whitespace-nowrap max-md:hidden">{{ investment.created_at | date: 'dd.MM.yyyy' }}</td>
                     <td class="whitespace-nowrap max-sm:hidden">
                        {{ term(investment).key | translate: term(investment).params }}
                     </td>
                     <td>
                        <span
                           class="rounded px-2 py-0.5 text-sm whitespace-nowrap text-white lowercase"
                           [class]="STATUS_COLORS[investment.status.slug] || 'bg-slate-500'"
                           >{{ investment.status.title }}</span
                        >
                     </td>
                     <td class="max-sm:hidden">
                        <ng-container *ngTemplateOutlet="rowActions; context: { $implicit: investment }" />
                     </td>
                  </tr>
                  <tr class="sm:hidden">
                     <td
                        colspan="7"
                        class="pt-0!"
                     >
                        <ng-container *ngTemplateOutlet="rowActions; context: { $implicit: investment }" />
                     </td>
                  </tr>
               </ng-template>
               <ng-template #emptymessage>
                  <tr>
                     <td
                        class="py-6 text-center"
                        colspan="7"
                     >
                        {{ loading ? '' : (DASHBOARD.INVESTMENTS_EMPTY | translate) }}
                     </td>
                  </tr>
               </ng-template>
            </p-table>
         </div>

         @if ($total() > $size) {
            <p-paginator
               class="w-full"
               [first]="($page() - 1) * $size"
               [rows]="$size"
               [totalRecords]="$total()"
               [showFirstLastIcon]="true"
               [pageLinkSize]="3"
               (onPageChange)="handlePage($event)"
            />
         }
      </section>
   `,
})
export class InvestorInvestmentsTableComponent {
   private readonly _panel: InvestorPanelService = inject(InvestorPanelService);

   public readonly I18N = INVESTMENTS_I18N_KEYS;
   public readonly DASHBOARD = DASHBOARD_I18N_KEYS;
   public readonly STATUS_COLORS: Record<string, string> = INVESTMENT_STATUS_COLORS;
   public readonly $size: number = this._panel.size;

   public $details: OutputEmitterRef<Investment> = output({ alias: 'details' });

   public readonly $investments: Signal<Investment[]> = computed(() => this._panel.investments);
   public readonly $total: Signal<number> = computed(() => this._panel.total);
   public readonly $page: Signal<number> = computed(() => this._panel.page);
   public readonly $loading: Signal<boolean> = computed(() => this._panel.loadingInvestments);

   public folio(investment: Investment): string {
      return compactFolio(investment.folio);
   }

   public term(investment: Investment) {
      return termLabel(investment.reward_cycle);
   }

   public handlePage(event: PaginatorState): void {
      this._panel.changePage({ page: (event.page ?? 0) + 1 });
   }
}
