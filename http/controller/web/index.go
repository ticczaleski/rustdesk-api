package web

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/global"
)

type Index struct {
}

func (i *Index) Index(c *gin.Context) {
	c.Redirect(302, "/_admin/")
}

func (i *Index) ConfigJs(c *gin.Context) {
	apiServer := global.Config.Rustdesk.ApiServer
	magicQueryonline := global.Config.Rustdesk.WebclientMagicQueryonline
	idServerHost := strings.Split(strings.TrimSpace(global.Config.Rustdesk.IdServer), ":")[0]
	rustdeskKey := strings.TrimSpace(global.Config.Rustdesk.Key)

	tmp := fmt.Sprintf(`localStorage.setItem('api-server', '%v');
const ws2_prefix = 'wc-';
localStorage.setItem(ws2_prefix+'api-server', '%v');

if ('%v' && !localStorage.getItem('custom-rendezvous-server')) {
  localStorage.setItem('custom-rendezvous-server', '%v');
}
if ('%v' && !localStorage.getItem('key')) {
  localStorage.setItem('key', '%v');
}
(function() {
  var h = window.location.hash || '';
  var m = h.match(/^#\/([0-9]{6,12})/);
  if (m && m[1]) {
    localStorage.setItem('remote-id', m[1]);
  }
})();

window.webclient_magic_queryonline = %d;
window.ws_host = '%v';
`, apiServer, apiServer, idServerHost, idServerHost, rustdeskKey, rustdeskKey, magicQueryonline, global.Config.Rustdesk.WsHost)

	c.Header("Content-Type", "application/javascript")
	c.String(200, tmp)
}
