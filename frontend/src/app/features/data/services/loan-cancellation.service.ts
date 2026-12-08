import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { environment } from '../../../../environments/environment.development';
import { API_ROUTES, HTTP_METHODS } from '../repository/api.repository';
import { DIALOG_I18N_KEYS } from '../repository/dialog.repository';
import { DialogsService } from './dialogs.service';
import { LoansListService } from './loans-list.service';

/**
 * Cancels an approved loan that couldn't be handed over: asks for confirmation & refreshes the table,
 * the money goes back to where it came from
 */
@Injectable({ providedIn: 'root' })
export class LoanCancellationService {
   private readonly _http: HttpClient = inject(HttpClient);
   private readonly _dialogs: DialogsService = inject(DialogsService);
   private readonly _list: LoansListService = inject(LoansListService);

   public async cancel({ id, folio }: { id: string; folio: string }): Promise<void> {
      try {
         await this._dialogs.confirmation({ message: DIALOG_I18N_KEYS.CONFIRM_CANCEL_LOAN, params: { folio } });
      } catch {
         return;
      }

      this._dialogs.loading = true;

      try {
         await firstValueFrom(
            this._http.request(HTTP_METHODS.POST, `${environment.apiUrl}${API_ROUTES.GETLOAN}${id}/cancel`),
         );

         this._list.reload();
      } catch {
         // the error interceptor already notifies the user
      } finally {
         this._dialogs.loading = false;
      }
   }
}
