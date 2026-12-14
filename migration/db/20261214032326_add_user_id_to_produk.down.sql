ALTER TABLE `produk`
DROP FOREIGN KEY `fk_produk_user`;

DROP INDEX `idx_produk_user_id` ON `produk`;

ALTER TABLE `produk`
DROP COLUMN `user_id`;