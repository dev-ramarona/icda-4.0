"use client";

import AssetLayoutGrid from "@/assets/layout";
import SwitchConfigure from "./switch";
import CardConfigure from "./card";
import { useState } from "react";
import TableAccounts from "./accounts/table";
import TableRoles from "./roles/table";
import { AnimatePresence, motion } from "motion/react";
import FormRoles from "./roles/form";
import FormAccounts from "./accounts/form";
import {
  accountsType,
  formatsType,
  menusType,
  permitsType,
  queryUserType,
  rolesType,
} from "../../models/model";
import FormFormats from "./formats/form";
import TableFormats from "./formats/table";
import FormPermits from "./permits/form";
import TablePermits from "./permits/table";
import SearchConfigure from "./search";
import AssetPagination from "@/assets/pagination";

export default function Configure({
  dataAccounts,
  dataRoles,
  dataFormats,
  totalAccounts,
  totalRoles,
  totalFormats,
  dataPermits,
  totalPermits,
  keyRoles,
  keyFormats,
  keyPermits,
  menus,
  tabs,
  canCreate,
  canUpdate,
  canDownload,
  countAccounts,
  querys,
}: {
  dataAccounts: accountsType[];
  dataRoles: rolesType[];
  dataFormats: formatsType[];
  totalAccounts: number;
  totalRoles: number;
  totalFormats: number;
  dataPermits: permitsType[];
  totalPermits: number;
  keyRoles: string[];
  keyFormats: string[];
  keyPermits: string[];
  menus: menusType[];
  tabs: string[];
  canCreate: boolean;
  canUpdate: boolean;
  canDownload?: boolean;
  countAccounts: number;
  querys: queryUserType;
}) {
  const [accountData, accountSet] = useState<accountsType>();
  const [roleData, roleSet] = useState<rolesType>();
  const [formatData, formatSet] = useState<formatsType>();
  const [permitData, permitSet] = useState<permitsType>();

  return (
    <AssetLayoutGrid label="User & access management">
      <SwitchConfigure config={querys.config} tabs={tabs} />

      {/* Form edit or create user */}
      {querys.config === "roles" ? (
        <FormRoles
          actionSet={roleSet}
          actionData={roleData}
          formatKeys={keyFormats}
          permitKeys={keyPermits}
        />
      ) : querys.config === "formats" ? (
        <FormFormats
          actionSet={formatSet}
          actionData={formatData}
          menus={menus}
        />
      ) : querys.config === "permits" ? (
        <FormPermits
          actionSet={permitSet}
          actionData={permitData}
          menus={menus}
        />
      ) : (
        <FormAccounts
          actionSet={accountSet}
          actionData={accountData}
          keyRoles={keyRoles}
        />
      )}

      {/* Summary card */}
      <CardConfigure
        accounts={countAccounts}
        roles={keyRoles.length}
        formats={keyFormats.length}
        permits={keyPermits.length}
      />

      {/* Search */}
      {querys.config === "roles" ? (
        <SearchConfigure
          config={"roles"}
          roleSet={roleSet}
          searchVal={querys.search}
          canCreate={canCreate}
          canDownload={canDownload}
        />
      ) : querys.config === "formats" ? (
        <SearchConfigure
          config={"formats"}
          formatSet={formatSet}
          searchVal={querys.search}
          canCreate={canCreate}
          canDownload={canDownload}
        />
      ) : querys.config === "permits" ? (
        <SearchConfigure
          config={"permits"}
          permitSet={permitSet}
          searchVal={querys.search}
          canCreate={canCreate}
          canDownload={canDownload}
        />
      ) : (
        <SearchConfigure
          config={"accounts"}
          accountSet={accountSet}
          searchVal={querys.search}
          canCreate={canCreate}
          canDownload={canDownload}
        />
      )}

      {/* Table */}
      <AnimatePresence mode="wait">
        {querys.config === "roles" ? (
          <motion.div
            key={querys.page + "roles"}
            initial={{ opacity: 0, x: 20 }}
            animate={{ opacity: 1, x: 0 }}
            exit={{ opacity: 0, x: -20 }}
            transition={{ duration: 0.2 }}
          >
            <TableRoles
              arrayObj={dataRoles}
              actionSet={canUpdate ? roleSet : undefined}
            />
          </motion.div>
        ) : querys.config === "formats" ? (
          <motion.div
            key={querys.page + "formats"}
            initial={{ opacity: 0, x: 20 }}
            animate={{ opacity: 1, x: 0 }}
            exit={{ opacity: 0, x: -20 }}
            transition={{ duration: 0.2 }}
          >
            <TableFormats
              arrayObj={dataFormats}
              actionSet={canUpdate ? formatSet : undefined}
            />
          </motion.div>
        ) : querys.config === "permits" ? (
          <motion.div
            key={querys.page + "permits"}
            initial={{ opacity: 0, x: 20 }}
            animate={{ opacity: 1, x: 0 }}
            exit={{ opacity: 0, x: -20 }}
            transition={{ duration: 0.2 }}
          >
            <TablePermits
              arrayObj={dataPermits}
              actionSet={canUpdate ? permitSet : undefined}
            />
          </motion.div>
        ) : (
          <motion.div
            key={querys.page + "accounts"}
            initial={{ opacity: 0, x: 20 }}
            animate={{ opacity: 1, x: 0 }}
            exit={{ opacity: 0, x: -20 }}
            transition={{ duration: 0.2 }}
          >
            <TableAccounts
              arrayObj={dataAccounts}
              actionSet={canUpdate ? accountSet : undefined}
            />
          </motion.div>
        )}
      </AnimatePresence>

      {/* Pagination */}
      <AssetPagination
        currentPage={querys.page || 1}
        limit={querys.limit || 10}
        total={
          querys.config === "roles"
            ? totalRoles
            : querys.config === "formats"
              ? totalFormats
              : querys.config === "permits"
                ? totalPermits
                : totalAccounts
        }
        queryKey="page"
      />
    </AssetLayoutGrid>
  );
}
