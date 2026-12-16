--- libpod/container_internal_common.go.orig	2026-11-25 14:00:00 UTC
+++ libpod/container_internal_common.go
@@ -194,7 +194,7 @@ func (c *Container) createInitRootfs() error {
 	}
 
 	c.config.Rootfs = tmpDir
-	c.config.RootfsOverlay = true
+	//c.config.RootfsOverlay = true
 	return nil
 }
 
