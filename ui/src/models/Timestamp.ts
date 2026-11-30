import { autoImplement } from 'src/helper/functions';
import type { ApiUser } from 'src/models/Authentication';

export interface Timestamp {
  ID: number;
  UserID: number;
  ComingTimestamp: Date;
  GoingTimestamp: Date|null;
  IsHomeoffice: boolean;
  IsHomeofficeGoing: boolean;
  Corrections: TimestampCorrection[];
  SuspiciousReason?: string;
}

export interface ApiTimestampGroup {
  Date: Date,
  IsHomeoffice: boolean,
  Timestamps: Timestamp[],
  WorkingHours: number,
  SubtractedHours: number,
  OvertimeHours: number,
}

export class TimestampGroup extends autoImplement<ApiTimestampGroup>() {
  public expanded: boolean = false;

  static fromApi(apiItem: ApiTimestampGroup) : TimestampGroup {
    return new TimestampGroup(apiItem);
  }
}

export interface TimestampCreateRequest {
  ComingTimestamp: Date;
  GoingTimestamp: Date;
  IsHomeoffice: boolean;
	ChangeReason: string;
}

export enum TimestampCorrectionSignedStatus {
  Accepted = 'accepted',
  Declined = 'declined',
}

export interface TimestampCorrection {
  ID: number;
  TimestampID: number;
  ChangeReason: string;
  NewComingTimestamp: Date;
  NewGoingTimestamp: Date;
  OldComingTimestamp: Date;
  OldGoingTimestamp: Date;
  Homeoffice: boolean;
  CreatedAt: Date;
  SignedStatus?: TimestampCorrectionSignedStatus;
  SignedUser?: ApiUser;
  SignedMessage?: string;
  SignedTimestamp?: Date;
}

/**
 * The day a correction belongs to. Timestamps created through a correction have
 * no old coming timestamp, so fall back to the new one.
 */
export function timestampCorrectionDay(correction: TimestampCorrection): Date {
  return new Date(correction.OldComingTimestamp).getFullYear() >= 1999
    ? correction.OldComingTimestamp
    : correction.NewComingTimestamp;
}

export interface TimestampCorrectionSignRequest {
  Status: TimestampCorrectionSignedStatus;
  Message?: string;
}

export interface TimestampCorrectionGrouped {
  [userId: number]: TimestampCorrection[];
}

export interface TimestampCorrectionCreateRequest {
  NewComingTimestamp: Date;
  NewGoingTimestamp?: Date;
  ChangeReason: string;
  IsHomeoffice: boolean;
}

export interface SumResponse {
  Total: number;
}

export interface OvertimeResponse {
  Total: number;
  Subtracted: number;
  Needed: number;
}

export interface TimestampYearMonthGrouped {
  [details: number]: number[];
}

export interface TimestampOvertimeReasonRequest {
  OvertimeReason: string;
}
