// Identità dell opportunità (source.tid) e ultimo nodo della supply chain: servono a riconoscere le richieste duplicate.
package openrtb

func (r BidRequest) TID() string {
	if r.Source == nil {
		return ""
	}
	return r.Source.TID
}

func (r BidRequest) LastSeller() string {
	if r.Source == nil || r.Source.SChain == nil || len(r.Source.SChain.Nodes) == 0 {
		return ""
	}
	return r.Source.SChain.Nodes[len(r.Source.SChain.Nodes)-1].ASI
}
