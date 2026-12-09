// Package copier provides MetaRPC's Go client for customer-controlled trade
// copying between supported MT4, MT5, cTrader and TradeLocker accounts.
//
// CopierService exposes Start, List, Pause and Remove. Requests carry the owner's
// ApiKey in gRPC metadata and the required user_key in the request body. Check both
// transport errors and the reply's Ok/Error fields before treating a call as successful.
//
// The SDK does not implement a local copier or select investments. Hosted terminals
// and running copiers are billed separately, including on broker demo accounts.
// Keep credentials server-side and verify symbol mapping and sizing with disposable
// demo accounts before enabling customer-directed copying.
//
// Authentication, lifecycle recipes and dated test results:
// https://metarpc.github.io/GoCopier/
//
// Setup options and service costs:
// https://mrpc.pro/start/copier
package copier
