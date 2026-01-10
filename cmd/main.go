package main

import (
	"log"
	"net/http"

	"github.com/alexnadreLamarre/grpc-channelz-debug-ui/pkg/api"
	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/channelz/grpc_channelz_v1"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cmd := BuildDebugCmd()
	if err := cmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

type clientProvider struct {
	client grpc_channelz_v1.ChannelzClient
}

func (c clientProvider) GetChannelZClient() (grpc_channelz_v1.ChannelzClient, error) {
	return c.client, nil
}

func BuildDebugCmd() *cobra.Command {
	var grpcAddr string
	var httpAddr string
	cmd := &cobra.Command{
		Use: "gdebug",
		RunE: func(cmd *cobra.Command, args []string) error {
			dialOpts := []grpc.DialOption{
				grpc.WithTransportCredentials(insecure.NewCredentials()),
			}
			cc, err := grpc.NewClient(grpcAddr, dialOpts...)
			if err != nil {
				return err
			}

			client := grpc_channelz_v1.NewChannelzClient(cc)

			server := api.NewServer(clientProvider{client})

			mux := http.NewServeMux()
			server.Register(mux)

			srv := http.Server{
				Addr:    httpAddr,
				Handler: mux,
			}

			return srv.ListenAndServe()
		},
	}
	cmd.Flags().StringVarP(&grpcAddr, "grpc-addr", "a", "127.0.0.1:4445", "grpc address of channelz service")
	cmd.Flags().StringVarP(&httpAddr, "ui-addr", "l", "127.0.0.1:4444", "addr for debug ui http address to listen on")

	return cmd
}
