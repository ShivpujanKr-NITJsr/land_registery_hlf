export interface Land {
  landId: string;
  parcelNumber: string;
  surveyNumber: string;
  title: string;
  location: string;
  district: string;
  state: string;
  areaSqFt: number;
  valuation: number;
  pricePerToken: number;
  totalTokens: number;
  availableTokens: number;
  tokenSymbol: string;
  ownerId: string;
  ownerName: string;
  status: string;
  txId?: string;
}

export interface LandToken {
  tokenId: string;
  landId: string;
  tokenSymbol: string;
  ownerId: string;
  ownerName: string;
  balance: number;
  lockedBalance: number;
  status: string;
}

export interface TransferItem {
  transferId: string;
  landId: string;
  fromOwnerId: string;
  toOwnerId: string;
  toOwnerName: string;
  tokenAmount: number;
  totalPrice: number;
  requestType: string;
  status: string;
  stateApprovedBy?: string;
  operatorApprovedBy?: string;
  rejectionReason?: string;
  remarks?: string;
  txId?: string;
}

export interface LedgerEvent {
  id: number;
  eventName: string;
  txId: string;
  blockNumber: number;
  payloadJson: string;
  processedAt: string;
}

export interface CustomerUser {
  id: string;
  fullName: string;
  email: string;
}
