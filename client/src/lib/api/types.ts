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

export type Account = {
	externalId: string;
	currency: string;
	availableBalance: string;
	status: string;
	createdAt: string;
};

export type ApiResponse<T> = {
	data: T;
};

export type Portfolio = {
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
	account_external_id: string;
};

export type RefreshResponse = {
	data: {
		user: PublicUserDto;
		expires_in: number;
	};
};

export type AccountDto = {
	external_id: string;
	currency: string;
	available_balance: string;
	status: string;
	created_at: string;
};

export type AccountsResponse = {
	accounts: AccountDto[];
};

export type PortfolioPositionDto = {
	instrument_id: number;
	exchange: string;
	symbol: string;
	name: string | null;
	currency: string;
	quantity: string;
	average_cost: string | null;
};

export type PortfolioDto = {
	currency: string;
	available_balance: string;
	positions: PortfolioPositionDto[];
};

export type PortfolioResponse = {
	portfolio: PortfolioDto;
};

type LegacyPortfolioPositionDto = {
	InstrumentID: number;
	Exchange: string;
	Symbol: string;
	Name: string | null;
	Currency: string;
	Quantity: string;
	AverageCost: string | null;
};

type LegacyPortfolioDto = {
	Currency: string;
	AvailableBalance: string;
	Positions: LegacyPortfolioPositionDto[];
};

export type OrderSide = "BUY" | "SELL";

export type PlaceMarketOrderRequest = {
	instrument_id: number;
	side: OrderSide;
	order_type: "MARKET";
	quantity: string;
	client_order_id: string;
};

export type OrderDto = {
	client_order_id: string;
	instrument_id: number;
	side: OrderSide;
	order_type: "MARKET";
	quantity: string;
	status: string;
	execution_venue: string;
};

export type ExecutionDto = {
	quantity: string;
	price: string;
	executed_at: string;
	source: string;
};

export type PlaceMarketOrderResponse = {
	order: OrderDto;
	execution: ExecutionDto;
};

export type PortfolioPayload =
	| PortfolioResponse
	| { portfolio: LegacyPortfolioDto };


export type InstrumentDto = {
	id: number;
	exchange: string;
	symbol: string;
	name: string | null;
	currency: string;
};

export type Instrument = {
	id: number;
	exchange: string;
	symbol: string;
	name: string | null;
	currency: string;
};

export type InstrumentSearchResponse = {
	instruments: InstrumentDto[];
};

export function normalizeInstrument(dto: InstrumentDto): Instrument {
	return {
		id: dto.id,
		exchange: dto.exchange,
		symbol: dto.symbol,
		name: dto.name,
		currency: dto.currency,
	};
}



export function normalizeLegacyPortfolio(dto: LegacyPortfolioDto): Portfolio {
	return {
		currency: dto.Currency,
		availableBalance: dto.AvailableBalance,
		positions: dto.Positions.map((position) => ({
			instrumentId: position.InstrumentID,
			exchange: position.Exchange,
			symbol: position.Symbol,
			name: position.Name,
			currency: position.Currency,
			quantity: position.Quantity,
			averageCost: position.AverageCost,
		})),
	};
}

export function normalizeUser(dto: PublicUserDto): PublicUser {
	return {
		id: dto.id,
		email: dto.email,
		status: dto.status,
		emailVerified: dto.email_verified,
	};
}

export function normalizeAccount(dto: AccountDto): Account {
	return {
		externalId: dto.external_id,
		currency: dto.currency,
		availableBalance: dto.available_balance,
		status: dto.status,
		createdAt: dto.created_at,
	};
}

export function normalizePortfolio(dto: PortfolioDto): Portfolio {
	return {
		currency: dto.currency,
		availableBalance: dto.available_balance,
		positions: dto.positions.map((position) => ({
			instrumentId: position.instrument_id,
			exchange: position.exchange,
			symbol: position.symbol,
			name: position.name,
			currency: position.currency,
			quantity: position.quantity,
			averageCost: position.average_cost,
		})),
	};
}
