export interface LandBoundaries {
  north: string;
  south: string;
  east: string;
  west: string;
}

export interface CurrentOwnerShare {
  ownerId: string;
  ownerName: string;
  relation: string;
  parentOwnerId?: string;
  tokens: number;
  sharePercent?: number;
  deedNumber?: string;
  acquiredAt?: string;
}

export interface OwnershipHistoryRecord {
  ownerId: string;
  ownerName: string;
  relation: string;
  parentOwnerId?: string;
  tokensHeld: number;
  sharePercent: number;
  deedNumber?: string;
  acquiredAt?: string;
  transferredAt?: string;
  txId?: string;
}

export interface Land {
  landId: string;
  parcelNumber: string;
  surveyNumber: string;
  khataNumber?: string;
  khesraNumber?: string;
  deedNumber?: string;
  registryOffice?: string;
  landType?: string;
  title: string;
  location: string;
  circle?: string;
  district: string;
  state: string;
  pinCode?: string;
  areaSqFt: number;
  areaUnit?: string;
  boundaries?: LandBoundaries;
  encumbranceStatus?: string;
  documentHash?: string;
  valuation: number;
  pricePerToken: number;
  totalTokens: number;
  availableTokens: number;
  tokenSymbol: string;
  ownerId: string;
  ownerName: string;
  currentOwners?: CurrentOwnerShare[];
  previousOwners?: OwnershipHistoryRecord[];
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
  toRelation?: string;
  toParentOwnerId?: string;
  deedNumber?: string;
  tokenAmount: number;
  totalPrice: number;
  requestType: string;
  status: string;
  paymentId?: string;
  paymentStatus?: string;
  stateApprovedBy?: string;
  operatorApprovedBy?: string;
  rejectionReason?: string;
  remarks?: string;
  txId?: string;
}

export interface Wallet {
  ownerId: string;
  ownerName: string;
  currency: string;
  availableBalance: number;
  escrowBalance: number;
  updatedAt: string;
}

export interface PaymentTx {
  paymentId: string;
  transferId: string;
  fromOwnerId: string;
  toOwnerId: string;
  amount: number;
  currency: string;
  txType: string;
  status: string;
  providerName: string;
  providerRef: string;
  remarks: string;
  createdAt: string;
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
