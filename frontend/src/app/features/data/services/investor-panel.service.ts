import { computed, effect, inject, Injectable, signal, Signal, WritableSignal } from '@angular/core';
import { HttpContext, httpResource, HttpResourceRef, HttpResourceRequest } from '@angular/common/http';
import { EndpointData } from '../../../interfaces/api';
import { InvestorBalance } from '../../../interfaces/cash-balance';
import { Investment, InvestmentsPage } from '../../../interfaces/investment';
import { API_CONTEXT, API_ROUTES, HTTP_METHODS } from '../repository/api.repository';
import { INVESTOR_PANEL_PAGE_SIZE } from '../repository/investments.repository';
import { environment } from '../../../../environments/environment.development';
import { SessionService } from './session.service';

/**
 * Own data of the investor that is logged in (its panel): its balance & its active
 * investments. It's only requested for investors & again every time the panel is
 * entered, so the data is fresh.
 */
@Injectable({ providedIn: 'root' })
export class InvestorPanelService {
   private readonly _session: SessionService = inject(SessionService);

   private readonly routes: Record<'balance' | 'investments', EndpointData> = {
      balance: { route: API_ROUTES.MYBALANCE, method: HTTP_METHODS.GET },
      investments: { route: API_ROUTES.MYINVESTMENTS, method: HTTP_METHODS.QUERY },
   };

   private readonly $version: WritableSignal<number> = signal(0);
   private readonly $page: WritableSignal<number> = signal(1);
   // last page received, so the table keeps its rows & paginator while the next page loads
   private readonly $last: WritableSignal<InvestmentsPage | undefined> = signal(undefined);

   private readonly $balance: HttpResourceRef<InvestorBalance | undefined> = httpResource<InvestorBalance>(
      (): HttpResourceRequest | undefined => {
         if (!this.isInvestor()) return undefined;

         this.$version();

         const { route, method } = this.routes.balance;
         const context: HttpContext = new HttpContext().set(API_CONTEXT.IGNORE_SUCCESS, true);

         return { url: `${environment.apiUrl}${route}`, method, context };
      },
   );

   private readonly $investments: HttpResourceRef<InvestmentsPage | undefined> = httpResource<InvestmentsPage>(
      (): HttpResourceRequest | undefined => {
         if (!this.isInvestor()) return undefined;

         this.$version();

         const { route, method } = this.routes.investments;
         const context: HttpContext = new HttpContext().set(API_CONTEXT.IGNORE_SUCCESS, true);

         return {
            url: `${environment.apiUrl}${route}`,
            method,
            body: { page: this.$page(), size: INVESTOR_PANEL_PAGE_SIZE },
            context,
         };
      },
   );

   private readonly $loading: Signal<boolean> = computed(() => this.$balance.isLoading());

   constructor() {
      effect(() => {
         if (this.$investments.hasValue()) this.$last.set(this.$investments.value());
      });
   }

   public get loading(): boolean {
      return this.$loading();
   }

   public get balance(): InvestorBalance | undefined {
      return this.$balance.hasValue() ? this.$balance.value() : undefined;
   }

   public get investments(): Investment[] {
      return this.$last()?.items ?? [];
   }

   public get total(): number {
      return this.$last()?.total ?? 0;
   }

   public get page(): number {
      return this.$page();
   }

   public get size(): number {
      return INVESTOR_PANEL_PAGE_SIZE;
   }

   public get loadingInvestments(): boolean {
      return this.$investments.isLoading();
   }

   /**
    * Asks for the data again from the first page (called when the panel is entered)
    */
   public enter(): void {
      // nothing of a previous visit (maybe of another user) is shown meanwhile
      this.$last.set(undefined);
      this.$page.set(1);
      this.$version.update((version: number) => version + 1);
   }

   public changePage({ page }: { page: number }): void {
      this.$page.set(page);
   }

   /**
    * Stores a balance received from the API (ex: after a cancellation request)
    */
   public update({ balance }: { balance: InvestorBalance }): void {
      this.$balance.set(balance);
   }

   private isInvestor(): boolean {
      return !!this._session.token && this._session.session?.profile === 'investor';
   }
}
