import { Component, computed, effect, inject, Signal, untracked } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { filter } from 'rxjs';
import { InvestorBalance } from '../../../../../../../interfaces/cash-balance';
import { Investment } from '../../../../../../../interfaces/investment';
import { SidebarSelection } from '../../../../../../../interfaces/sidebar';
import { UserProfile } from '../../../../../../../interfaces/user';
import { compactFolio } from '../../../../../../data/repository/cash-balance.repository';
import { DIALOG_I18N_KEYS } from '../../../../../../data/repository/dialog.repository';
import { APPLICATION_MODULES } from '../../../../../../data/repository/navigation.repository';
import { SIDEBAR_OPTIONS, SIDEBAR_SECTIONS } from '../../../../../../data/repository/sidebar.repository';
import { BorrowerLoansService } from '../../../../../../data/services/borrower-loans.service';
import { BorrowerPanelService } from '../../../../../../data/services/borrower-panel.service';
import { DialogsService } from '../../../../../../data/services/dialogs.service';
import { InvestmentCancellationService } from '../../../../../../data/services/investment-cancellation.service';
import { InvestmentsService } from '../../../../../../data/services/investments.service';
import { InvestorPanelService } from '../../../../../../data/services/investor-panel.service';
import { SessionService } from '../../../../../../data/services/session.service';
import { SidebarService } from '../../../../../../data/services/sidebar.service';
import { InvestmentCancellationDialogComponent } from '../../../../common/dialogs/views/investments/investment-cancellation.dialog.component';
import { InvestmentDetailDialogComponent } from '../../../../common/dialogs/views/investments/investment-detail.dialog.component';
import { BorrowerDashboardComponent } from './components/borrower-dashboard.component';
import { InvestorCancellationNoticeComponent } from './components/investor-cancellation-notice.component';
import { InvestorDashboardComponent } from './components/investor-dashboard.component';
import { InvestorInvestmentsTableComponent } from './components/investor-investments-table.component';

/**
 * Panel of the profiles that have one: the investor's & the borrower's
 */
@Component({
   selector: 'fi-dashboard-page-component',
   imports: [
      InvestorDashboardComponent,
      InvestorCancellationNoticeComponent,
      InvestorInvestmentsTableComponent,
      BorrowerDashboardComponent,
   ],
   host: { class: 'flex flex-col' },
   template: `
      @if ($profile() === 'investor') {
         <div class="flex w-full flex-col gap-4">
            <fi-investor-cancellation-notice-component />
            <fi-investor-dashboard-component />
            <fi-investor-investments-table-component (details)="handleDetails({ investment: $event })" />
         </div>
      } @else if ($profile() === 'borrower') {
         <fi-borrower-dashboard-component class="flex flex-auto flex-col" />
      }
   `,
})
export class DashboardPageComponent {
   private readonly _session: SessionService = inject(SessionService);
   private readonly _sidebar: SidebarService = inject(SidebarService);
   private readonly _dialogs: DialogsService = inject(DialogsService);
   private readonly _panel: InvestorPanelService = inject(InvestorPanelService);
   private readonly _investments: InvestmentsService = inject(InvestmentsService);
   private readonly _cancellation: InvestmentCancellationService = inject(InvestmentCancellationService);
   private readonly _borrowerPanel: BorrowerPanelService = inject(BorrowerPanelService);
   private readonly _borrowerLoans: BorrowerLoansService = inject(BorrowerLoansService);

   public readonly $profile: Signal<UserProfile | undefined> = computed(() => this._session.session?.profile);

   constructor() {
      // the data is asked again every time the panel is entered
      if (this._session.session?.profile === 'investor') this._panel.enter();

      if (this._session.session?.profile === 'borrower') {
         this._borrowerPanel.enter();
         this._borrowerLoans.enter();
      }

      // a cancellation request needs at least 1 active investment & none pending
      effect(() => {
         const balance: InvestorBalance | undefined = this._panel.balance;
         const disabled: boolean = !balance || balance.active_investments === 0 || balance.pending_cancellation;

         untracked(() => this._sidebar.setDisabled({ option: SIDEBAR_OPTIONS.DASHBOARD_CANCELLATION, disabled }));
      });

      this._sidebar.selection$
         .pipe(
            filter(
               ({ module, section }: SidebarSelection) =>
                  module === APPLICATION_MODULES.DASHBOARD && section === SIDEBAR_SECTIONS.DASHBOARD_ACTIONS,
            ),
            takeUntilDestroyed(),
         )
         .subscribe(({ option }: SidebarSelection) => {
            if (option === SIDEBAR_OPTIONS.DASHBOARD_CANCELLATION) this.handleCancellation();
         });
   }

   public handleDetails({ investment }: { investment: Investment }): void {
      this._investments.selected = investment;
      this._dialogs.newDialog({
         title: DIALOG_I18N_KEYS.INVESTMENT_DETAIL_TITLE,
         titleParams: { folio: compactFolio(investment.folio) },
         component: InvestmentDetailDialogComponent,
         size: 'sm',
      });
   }

   private handleCancellation(): void {
      this._cancellation.startOwn();
      this._dialogs.newDialog({
         title: DIALOG_I18N_KEYS.CANCELLATION_TITLE,
         component: InvestmentCancellationDialogComponent,
         size: 'lg',
      });
   }
}
