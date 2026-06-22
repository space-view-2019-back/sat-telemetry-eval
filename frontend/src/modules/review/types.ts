// types.ts - DTO、领域模型、枚举

export enum ReviewStatus {
  Pending = 'pending',
  Approved = 'approved',
  Rejected = 'rejected',
  Cancelled = 'cancelled',
}

export interface ReviewDTO {
  id: string;
  documentId: string;
  documentTitle: string;
  reviewerId: string;
  reviewerName: string;
  status: ReviewStatus;
  comment: string;
  createdAt: string;
  updatedAt: string;
}

export interface ReviewQueryDTO {
  page: number;
  pageSize: number;
  documentId?: string;
  status?: ReviewStatus;
  reviewerId?: string;
}

export interface SubmitReviewDTO {
  comment: string;
  status: ReviewStatus;
}
