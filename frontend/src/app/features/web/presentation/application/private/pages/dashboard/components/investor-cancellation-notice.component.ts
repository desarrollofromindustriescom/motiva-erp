import { Component, computed, inject, Signal } from '@angular/core';
import { TranslatePipe } from '@ngx-translate/core';
import { InvestorBalance } from '../../../../../../../../interfaces/cash-balance';
import { DASHBOARD_I18N_KEYS } from '../../../../../../../data/repository/dashboard.repository';
import { InvestorPanelService } from '../../../../../../../data/services/investor-panel.service';

type Notice = 'pending' | 'aproved' | 'rejected';

/**
 * State of the cancellation request of the investor: in review while it is pending,
 * or its answer during the 24 hours after it was given
 */
@Component({
   selector: 'fi-investor-cancellation-notice-component',
   imports: [TranslatePipe],
   host: { class: 'contents' },
   template: `
      @let notice = $notice();

      @if (notice) {
         <div
            class="flex w-full items-center gap-3 rounded-2xl border-2 p-4"
            role="status"
            [class]="STYLES[notice].color"
         >
            <i [class]="'bx text-2xl ' + STYLES[notice].icon"></i>
            <p class="text-sm font-medium">{{ STYLES[notice].message | translate }}</p>
         </div>
      }
   `,
})
export class InvestorCancellationNoticeComponent {
   private readonly _panel: InvestorPanelService = inject(InvestorPanelService);

   // the color marks the border, the text & the icon of each state
   public readonly STYLES: Record<Notice, { color: string; icon: string; message: string }> = {
      pending: {
         color: 'border-main text-main',
         icon: 'bx-clock',
         message: DASHBOARD_I18N_KEYS.CANCELLATION_PENDING,
      },
      aproved: {
         color: 'border-green-600 text-green-600',
         icon: 'bx-check-circle',
         message: DASHBOARD_I18N_KEYS.CANCELLATION_APPROVED,
      },
      rejected: {
         color: 'border-red-500 text-red-500',
         icon: 'bx-x-circle',
         message: DASHBOARD_I18N_KEYS.CANCELLATION_REJECTED,
      },
   };

   // a pending request is newer than any answer
   public readonly $notice: Signal<Notice | null> = computed(() => {
      const balance: InvestorBalance | undefined = this._panel.balance;

      if (balance?.pending_cancellation) return 'pending';

      return balance?.resolution?.status ?? null;
   });
}
