import { HttpClient } from '@angular/common/http';
import { inject, Injectable, signal, WritableSignal } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { environment } from '../../../../environments/environment.development';
import { API_ROUTES, HTTP_METHODS } from '../repository/api.repository';
import { DIALOG_I18N_KEYS } from '../repository/dialog.repository';
import { DialogsService } from './dialogs.service';
import { UsersListService } from './users-list.service';

/**
 * Activates a rejected user from the users table or from its detail dialog: asks for
 * confirmation, closes the open dialogs & refreshes the table afterwards
 */
@Injectable({ providedIn: 'root' })
export class UserApprovalService {
   private readonly _http: HttpClient = inject(HttpClient);
   private readonly _dialogs: DialogsService = inject(DialogsService);
   private readonly _list: UsersListService = inject(UsersListService);

   private readonly $approving: WritableSignal<string | null> = signal(null);

   /**
    * Id of the user being approved, so its buttons can be disabled
    */
   public get approving(): string | null {
      return this.$approving();
   }

   public async approve({ id }: { id: string }): Promise<void> {
      if (this.$approving()) return;

      try {
         await this._dialogs.confirmation({ message: DIALOG_I18N_KEYS.CONFIRM_APPROVE_USER });
      } catch {
         return;
      }

      this.$approving.set(id);
      this._dialogs.loading = true;

      try {
         await firstValueFrom(
            this._http.request(HTTP_METHODS.POST, `${environment.apiUrl}${API_ROUTES.GETUSER}${id}/approve`),
         );

         this._dialogs.closeDialogs();
         this._list.reload();
      } catch {
         // the error interceptor already notifies the user
      } finally {
         this.$approving.set(null);
         this._dialogs.loading = false;
      }
   }
}
