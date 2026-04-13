package server

import (
	"fmt"
	"net"

	bankruptcypb "ScoringApp/gen/genproto/external/bankruptcy"
	bkipb "ScoringApp/gen/genproto/external/bki"
	fnspb "ScoringApp/gen/genproto/external/fns"
	fssppb "ScoringApp/gen/genproto/external/fssp"
	mvdpb "ScoringApp/gen/genproto/external/mvd"

	"google.golang.org/grpc"
)

type GRPCServer struct {
	addr   string
	server *grpc.Server

	mvdService        mvdpb.MVDServiceServer
	fsspService       fssppb.FSSPServiceServer
	bankruptcyService bankruptcypb.BankruptcyServiceServer
	fnsService        fnspb.FNSEmployerServiceServer
	bkiService        bkipb.BKIServiceServer
}

func NewGRPCServer(
	addr string,
	mvdService mvdpb.MVDServiceServer,
	fsspService fssppb.FSSPServiceServer,
	bankruptcyService bankruptcypb.BankruptcyServiceServer,
	fnsService fnspb.FNSEmployerServiceServer,
	bkiService bkipb.BKIServiceServer,
) (*GRPCServer, error) {
	s := grpc.NewServer()

	if mvdService != nil {
		mvdpb.RegisterMVDServiceServer(s, mvdService)
	}
	if fsspService != nil {
		fssppb.RegisterFSSPServiceServer(s, fsspService)
	}
	if bankruptcyService != nil {
		bankruptcypb.RegisterBankruptcyServiceServer(s, bankruptcyService)
	}
	if fnsService != nil {
		fnspb.RegisterFNSEmployerServiceServer(s, fnsService)
	}
	if bkiService != nil {
		bkipb.RegisterBKIServiceServer(s, bkiService)
	}

	return &GRPCServer{
		addr:              addr,
		server:            s,
		mvdService:        mvdService,
		fsspService:       fsspService,
		bankruptcyService: bankruptcyService,
		fnsService:        fnsService,
		bkiService:        bkiService,
	}, nil
}

func (g *GRPCServer) Run() error {
	lis, err := net.Listen("tcp", g.addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", g.addr, err)
	}

	return g.server.Serve(lis)
}
