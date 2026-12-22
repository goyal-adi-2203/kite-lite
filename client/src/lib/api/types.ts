export type PublicUserDto = {
	id: number;
	email: string;
	status: string;
	email_verified: boolean;
};

export type PublicUser = {
	id: number;
	email: string;
	status: string;
	emailVerified: boolean;
};

export function normalizeUser(dto: PublicUserDto): PublicUser {
	return {
		id: dto.id,
		email: dto.email,
		status: dto.status,
		emailVerified: dto.email_verified,
	};
}

export type Account = {
	id: number;
	externalId: string;
	currency: string;
	availableBalance: string;
	status: string;
	createdAt: string;
};

export type Portfolio = {
	accountId: number;
	currency: string;
	availableBalance: string;
	positions: PortfolioPosition[];
};

export type PortfolioPosition = {
	instrumentId: number;
	exchange: string;
	symbol: string;
	name: string | null;
	currency: string;
	quantity: string;
	averageCost: string | null;
};


export type SignupResponse = {
  user: PublicUserDto;
  account_id: string;
};

export type RefreshResponse = {
  data: {
    user: PublicUserDto;
    expires_in: number;
  };
};

