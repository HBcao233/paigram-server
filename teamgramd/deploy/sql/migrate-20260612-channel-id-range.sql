-- Keep channel ids in the channel/megagroup peer-id range (>= 2^30).
-- Without this, positive chat ids and channel ids collide and dialogs are
-- misclassified as PEER_CHAT by mtproto.MakePeerDialogId/GetPeerUtilByPeerDialogId.
ALTER TABLE `channels` AUTO_INCREMENT = 1073741824;
