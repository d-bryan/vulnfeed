--
-- PostgreSQL database dump
--

\restrict ay1Gf6m72c8fyyTHfZagVF5lTVZimsRtGZrrxjpYgY55htspjl8CnwtaZcJVrdM

-- Dumped from database version 18.7 (Debian 18.7-1.pgdg13+5)
-- Dumped by pg_dump version 18.7 (Debian 18.7-1.pgdg13+5)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: cpe; Type: SCHEMA; Schema: -; Owner: vulnfeed_ingest
--

CREATE SCHEMA cpe;


ALTER SCHEMA cpe OWNER TO vulnfeed_ingest;

--
-- Name: cve; Type: SCHEMA; Schema: -; Owner: vulnfeed_ingest
--

CREATE SCHEMA cve;


ALTER SCHEMA cve OWNER TO vulnfeed_ingest;

--
-- Name: meta; Type: SCHEMA; Schema: -; Owner: vulnfeed_ingest
--

CREATE SCHEMA meta;


ALTER SCHEMA meta OWNER TO vulnfeed_ingest;

--
-- Name: msrc; Type: SCHEMA; Schema: -; Owner: vulnfeed_ingest
--

CREATE SCHEMA msrc;


ALTER SCHEMA msrc OWNER TO vulnfeed_ingest;

--
-- Name: oval; Type: SCHEMA; Schema: -; Owner: vulnfeed_ingest
--

CREATE SCHEMA oval;


ALTER SCHEMA oval OWNER TO vulnfeed_ingest;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: categorized_cpes; Type: TABLE; Schema: cpe; Owner: vulnfeed_ingest
--

CREATE TABLE cpe.categorized_cpes (
    id bigint NOT NULL,
    fetch_type character varying(3),
    title text,
    cpe_uri character varying(255),
    cpe_fs character varying(255),
    part character varying(255),
    vendor character varying(255),
    product character varying(255),
    version character varying(255),
    update character varying(255),
    edition character varying(255),
    language character varying(255),
    software_edition character varying(255),
    target_software character varying(255),
    target_hardware character varying(255),
    other character varying(255),
    deprecated boolean
);


ALTER TABLE cpe.categorized_cpes OWNER TO vulnfeed_ingest;

--
-- Name: categorized_cpes_id_seq; Type: SEQUENCE; Schema: cpe; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cpe.categorized_cpes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cpe.categorized_cpes_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: categorized_cpes_id_seq; Type: SEQUENCE OWNED BY; Schema: cpe; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cpe.categorized_cpes_id_seq OWNED BY cpe.categorized_cpes.id;


--
-- Name: fetch_meta; Type: TABLE; Schema: cpe; Owner: vulnfeed_ingest
--

CREATE TABLE cpe.fetch_meta (
    id bigint NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    go_cpe_dict_revision text,
    schema_version bigint,
    last_fetched_at timestamp with time zone
);


ALTER TABLE cpe.fetch_meta OWNER TO vulnfeed_ingest;

--
-- Name: fetch_meta_id_seq; Type: SEQUENCE; Schema: cpe; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cpe.fetch_meta_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cpe.fetch_meta_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: fetch_meta_id_seq; Type: SEQUENCE OWNED BY; Schema: cpe; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cpe.fetch_meta_id_seq OWNED BY cpe.fetch_meta.id;


--
-- Name: cisco_bug_ids; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.cisco_bug_ids (
    id bigint NOT NULL,
    cisco_id bigint,
    bug_id character varying(255)
);


ALTER TABLE cve.cisco_bug_ids OWNER TO vulnfeed_ingest;

--
-- Name: cisco_bug_ids_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.cisco_bug_ids_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.cisco_bug_ids_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: cisco_bug_ids_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.cisco_bug_ids_id_seq OWNED BY cve.cisco_bug_ids.id;


--
-- Name: cisco_cwe_ids; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.cisco_cwe_ids (
    id bigint NOT NULL,
    cisco_id bigint,
    cwe_id character varying(255)
);


ALTER TABLE cve.cisco_cwe_ids OWNER TO vulnfeed_ingest;

--
-- Name: cisco_cwe_ids_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.cisco_cwe_ids_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.cisco_cwe_ids_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: cisco_cwe_ids_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.cisco_cwe_ids_id_seq OWNED BY cve.cisco_cwe_ids.id;


--
-- Name: cisco_products; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.cisco_products (
    id bigint NOT NULL,
    cisco_id bigint,
    uri character varying(255),
    formatted_string character varying(255),
    well_formed_name text,
    part character varying(255),
    vendor character varying(255),
    product character varying(255),
    version character varying(255),
    update character varying(255),
    edition character varying(255),
    language character varying(255),
    software_edition character varying(255),
    target_sw character varying(255),
    target_hw character varying(255),
    other character varying(255),
    version_start_excluding character varying(255),
    version_start_including character varying(255),
    version_end_excluding character varying(255),
    version_end_including character varying(255)
);


ALTER TABLE cve.cisco_products OWNER TO vulnfeed_ingest;

--
-- Name: cisco_products_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.cisco_products_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.cisco_products_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: cisco_products_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.cisco_products_id_seq OWNED BY cve.cisco_products.id;


--
-- Name: cisco_references; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.cisco_references (
    id bigint NOT NULL,
    cisco_id bigint,
    link text,
    source character varying(255),
    tags character varying(255),
    name text
);


ALTER TABLE cve.cisco_references OWNER TO vulnfeed_ingest;

--
-- Name: cisco_references_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.cisco_references_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.cisco_references_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: cisco_references_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.cisco_references_id_seq OWNED BY cve.cisco_references.id;


--
-- Name: ciscos; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.ciscos (
    id bigint NOT NULL,
    advisory_id character varying(255),
    title character varying(256),
    summary text,
    sir character varying(255),
    cve_id character varying(255),
    first_published timestamp with time zone,
    last_updated timestamp with time zone
);


ALTER TABLE cve.ciscos OWNER TO vulnfeed_ingest;

--
-- Name: ciscos_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.ciscos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.ciscos_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: ciscos_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.ciscos_id_seq OWNED BY cve.ciscos.id;


--
-- Name: euvd_aliases; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.euvd_aliases (
    id bigint NOT NULL,
    euvd_id bigint,
    alias character varying(255)
);


ALTER TABLE cve.euvd_aliases OWNER TO vulnfeed_ingest;

--
-- Name: euvd_aliases_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.euvd_aliases_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.euvd_aliases_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: euvd_aliases_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.euvd_aliases_id_seq OWNED BY cve.euvd_aliases.id;


--
-- Name: euvd_references; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.euvd_references (
    id bigint NOT NULL,
    euvd_id bigint,
    link text,
    source character varying(255),
    tags character varying(255),
    name text
);


ALTER TABLE cve.euvd_references OWNER TO vulnfeed_ingest;

--
-- Name: euvd_references_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.euvd_references_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.euvd_references_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: euvd_references_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.euvd_references_id_seq OWNED BY cve.euvd_references.id;


--
-- Name: euvds; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.euvds (
    id bigint NOT NULL,
    euvd_id character varying(255),
    enisa_uuid character varying(255),
    description text,
    date_published timestamp with time zone,
    date_updated timestamp with time zone,
    base_score numeric,
    base_score_version character varying(3),
    base_score_vector character varying(255),
    assigner character varying(255),
    epss numeric,
    exploited_since timestamp with time zone
);


ALTER TABLE cve.euvds OWNER TO vulnfeed_ingest;

--
-- Name: euvds_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.euvds_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.euvds_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: euvds_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.euvds_id_seq OWNED BY cve.euvds.id;


--
-- Name: fetch_meta; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.fetch_meta (
    id bigint NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    go_cve_dict_revision text,
    schema_version bigint,
    last_fetched_at timestamp with time zone
);


ALTER TABLE cve.fetch_meta OWNER TO vulnfeed_ingest;

--
-- Name: fetch_meta_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.fetch_meta_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.fetch_meta_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: fetch_meta_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.fetch_meta_id_seq OWNED BY cve.fetch_meta.id;


--
-- Name: fortinet_cpes; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.fortinet_cpes (
    id bigint NOT NULL,
    fortinet_id bigint,
    uri character varying(255),
    formatted_string character varying(255),
    well_formed_name text,
    part character varying(255),
    vendor character varying(255),
    product character varying(255),
    version character varying(255),
    update character varying(255),
    edition character varying(255),
    language character varying(255),
    software_edition character varying(255),
    target_sw character varying(255),
    target_hw character varying(255),
    other character varying(255),
    version_start_excluding character varying(255),
    version_start_including character varying(255),
    version_end_excluding character varying(255),
    version_end_including character varying(255)
);


ALTER TABLE cve.fortinet_cpes OWNER TO vulnfeed_ingest;

--
-- Name: fortinet_cpes_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.fortinet_cpes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.fortinet_cpes_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: fortinet_cpes_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.fortinet_cpes_id_seq OWNED BY cve.fortinet_cpes.id;


--
-- Name: fortinet_cvss3; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.fortinet_cvss3 (
    id bigint NOT NULL,
    fortinet_id bigint,
    vector_string character varying(255),
    attack_vector character varying(255),
    attack_complexity character varying(255),
    privileges_required character varying(255),
    user_interaction character varying(255),
    scope character varying(255),
    confidentiality_impact character varying(255),
    integrity_impact character varying(255),
    availability_impact character varying(255),
    base_score numeric,
    base_severity character varying(255),
    exploitability_score numeric,
    impact_score numeric
);


ALTER TABLE cve.fortinet_cvss3 OWNER TO vulnfeed_ingest;

--
-- Name: fortinet_cvss3_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.fortinet_cvss3_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.fortinet_cvss3_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: fortinet_cvss3_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.fortinet_cvss3_id_seq OWNED BY cve.fortinet_cvss3.id;


--
-- Name: fortinet_cwes; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.fortinet_cwes (
    id bigint NOT NULL,
    fortinet_id bigint,
    cwe_id character varying(255)
);


ALTER TABLE cve.fortinet_cwes OWNER TO vulnfeed_ingest;

--
-- Name: fortinet_cwes_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.fortinet_cwes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.fortinet_cwes_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: fortinet_cwes_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.fortinet_cwes_id_seq OWNED BY cve.fortinet_cwes.id;


--
-- Name: fortinet_references; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.fortinet_references (
    id bigint NOT NULL,
    fortinet_id bigint,
    link text,
    source character varying(255),
    tags character varying(255),
    name text
);


ALTER TABLE cve.fortinet_references OWNER TO vulnfeed_ingest;

--
-- Name: fortinet_references_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.fortinet_references_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.fortinet_references_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: fortinet_references_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.fortinet_references_id_seq OWNED BY cve.fortinet_references.id;


--
-- Name: fortinets; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.fortinets (
    id bigint NOT NULL,
    advisory_id character varying(255),
    cve_id character varying(255),
    title character varying(255),
    summary text,
    descriptions text,
    published_date timestamp with time zone,
    last_modified_date timestamp with time zone,
    advisory_url text
);


ALTER TABLE cve.fortinets OWNER TO vulnfeed_ingest;

--
-- Name: fortinets_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.fortinets_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.fortinets_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: fortinets_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.fortinets_id_seq OWNED BY cve.fortinets.id;


--
-- Name: jvn_certs; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.jvn_certs (
    id bigint NOT NULL,
    jvn_id bigint,
    title text,
    link text
);


ALTER TABLE cve.jvn_certs OWNER TO vulnfeed_ingest;

--
-- Name: jvn_certs_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.jvn_certs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.jvn_certs_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: jvn_certs_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.jvn_certs_id_seq OWNED BY cve.jvn_certs.id;


--
-- Name: jvn_cpes; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.jvn_cpes (
    id bigint NOT NULL,
    jvn_id bigint,
    uri character varying(255),
    formatted_string character varying(255),
    well_formed_name text,
    part character varying(255),
    vendor character varying(255),
    product character varying(255),
    version character varying(255),
    update character varying(255),
    edition character varying(255),
    language character varying(255),
    software_edition character varying(255),
    target_sw character varying(255),
    target_hw character varying(255),
    other character varying(255),
    version_start_excluding character varying(255),
    version_start_including character varying(255),
    version_end_excluding character varying(255),
    version_end_including character varying(255)
);


ALTER TABLE cve.jvn_cpes OWNER TO vulnfeed_ingest;

--
-- Name: jvn_cpes_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.jvn_cpes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.jvn_cpes_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: jvn_cpes_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.jvn_cpes_id_seq OWNED BY cve.jvn_cpes.id;


--
-- Name: jvn_cvss2; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.jvn_cvss2 (
    id bigint NOT NULL,
    jvn_id bigint,
    vector_string character varying(255),
    access_vector character varying(255),
    access_complexity character varying(255),
    authentication character varying(255),
    confidentiality_impact character varying(255),
    integrity_impact character varying(255),
    availability_impact character varying(255),
    base_score numeric,
    severity character varying(255)
);


ALTER TABLE cve.jvn_cvss2 OWNER TO vulnfeed_ingest;

--
-- Name: jvn_cvss2_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.jvn_cvss2_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.jvn_cvss2_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: jvn_cvss2_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.jvn_cvss2_id_seq OWNED BY cve.jvn_cvss2.id;


--
-- Name: jvn_cvss3; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.jvn_cvss3 (
    id bigint NOT NULL,
    jvn_id bigint,
    vector_string character varying(255),
    attack_vector character varying(255),
    attack_complexity character varying(255),
    privileges_required character varying(255),
    user_interaction character varying(255),
    scope character varying(255),
    confidentiality_impact character varying(255),
    integrity_impact character varying(255),
    availability_impact character varying(255),
    base_score numeric,
    base_severity character varying(255),
    exploitability_score numeric,
    impact_score numeric
);


ALTER TABLE cve.jvn_cvss3 OWNER TO vulnfeed_ingest;

--
-- Name: jvn_cvss3_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.jvn_cvss3_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.jvn_cvss3_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: jvn_cvss3_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.jvn_cvss3_id_seq OWNED BY cve.jvn_cvss3.id;


--
-- Name: jvn_references; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.jvn_references (
    id bigint NOT NULL,
    jvn_id bigint,
    link text,
    source character varying(255),
    tags character varying(255),
    name text
);


ALTER TABLE cve.jvn_references OWNER TO vulnfeed_ingest;

--
-- Name: jvn_references_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.jvn_references_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.jvn_references_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: jvn_references_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.jvn_references_id_seq OWNED BY cve.jvn_references.id;


--
-- Name: jvns; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.jvns (
    id bigint NOT NULL,
    cve_id character varying(255),
    title character varying(255),
    summary text,
    jvn_link character varying(255),
    jvn_id character varying(255),
    published_date timestamp with time zone,
    last_modified_date timestamp with time zone
);


ALTER TABLE cve.jvns OWNER TO vulnfeed_ingest;

--
-- Name: jvns_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.jvns_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.jvns_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: jvns_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.jvns_id_seq OWNED BY cve.jvns.id;


--
-- Name: mitre_configuration_supporting_media; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_configuration_supporting_media (
    id bigint NOT NULL,
    mitre_configuration_id bigint,
    type character varying(256),
    base64 boolean,
    value text
);


ALTER TABLE cve.mitre_configuration_supporting_media OWNER TO vulnfeed_ingest;

--
-- Name: mitre_configuration_supporting_media_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_configuration_supporting_media_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_configuration_supporting_media_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_configuration_supporting_media_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_configuration_supporting_media_id_seq OWNED BY cve.mitre_configuration_supporting_media.id;


--
-- Name: mitre_configurations; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_configurations (
    id bigint NOT NULL,
    mitre_container_id bigint,
    lang character varying(255),
    value text
);


ALTER TABLE cve.mitre_configurations OWNER TO vulnfeed_ingest;

--
-- Name: mitre_configurations_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_configurations_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_configurations_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_configurations_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_configurations_id_seq OWNED BY cve.mitre_configurations.id;


--
-- Name: mitre_containers; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_containers (
    id bigint NOT NULL,
    mitre_id bigint,
    container_type character varying(255),
    title character varying(256),
    source text,
    date_assigned timestamp with time zone,
    date_public timestamp with time zone
);


ALTER TABLE cve.mitre_containers OWNER TO vulnfeed_ingest;

--
-- Name: mitre_containers_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_containers_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_containers_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_containers_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_containers_id_seq OWNED BY cve.mitre_containers.id;


--
-- Name: mitre_credits; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_credits (
    id bigint NOT NULL,
    mitre_container_id bigint,
    type character varying(255),
    lang character varying(255),
    "user" character varying(255),
    value text
);


ALTER TABLE cve.mitre_credits OWNER TO vulnfeed_ingest;

--
-- Name: mitre_credits_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_credits_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_credits_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_credits_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_credits_id_seq OWNED BY cve.mitre_credits.id;


--
-- Name: mitre_cve_metadata; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_cve_metadata (
    id bigint NOT NULL,
    mitre_id bigint,
    cve_id character varying(255),
    assigner_org_id character varying(255),
    assigner_short_name character varying(32),
    requester_user_id character varying(255),
    serial bigint,
    state character varying(255),
    date_published timestamp with time zone,
    date_updated timestamp with time zone,
    date_reserved timestamp with time zone,
    date_rejected timestamp with time zone
);


ALTER TABLE cve.mitre_cve_metadata OWNER TO vulnfeed_ingest;

--
-- Name: mitre_cve_metadata_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_cve_metadata_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_cve_metadata_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_cve_metadata_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_cve_metadata_id_seq OWNED BY cve.mitre_cve_metadata.id;


--
-- Name: mitre_description_supporting_media; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_description_supporting_media (
    id bigint NOT NULL,
    mitre_description_id bigint,
    type character varying(256),
    base64 boolean,
    value text
);


ALTER TABLE cve.mitre_description_supporting_media OWNER TO vulnfeed_ingest;

--
-- Name: mitre_description_supporting_media_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_description_supporting_media_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_description_supporting_media_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_description_supporting_media_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_description_supporting_media_id_seq OWNED BY cve.mitre_description_supporting_media.id;


--
-- Name: mitre_descriptions; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_descriptions (
    id bigint NOT NULL,
    mitre_container_id bigint,
    lang character varying(255),
    value text
);


ALTER TABLE cve.mitre_descriptions OWNER TO vulnfeed_ingest;

--
-- Name: mitre_descriptions_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_descriptions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_descriptions_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_descriptions_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_descriptions_id_seq OWNED BY cve.mitre_descriptions.id;


--
-- Name: mitre_exploit_supporting_media; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_exploit_supporting_media (
    id bigint NOT NULL,
    mitre_exploit_id bigint,
    type character varying(256),
    base64 boolean,
    value text
);


ALTER TABLE cve.mitre_exploit_supporting_media OWNER TO vulnfeed_ingest;

--
-- Name: mitre_exploit_supporting_media_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_exploit_supporting_media_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_exploit_supporting_media_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_exploit_supporting_media_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_exploit_supporting_media_id_seq OWNED BY cve.mitre_exploit_supporting_media.id;


--
-- Name: mitre_exploits; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_exploits (
    id bigint NOT NULL,
    mitre_container_id bigint,
    lang character varying(255),
    value text
);


ALTER TABLE cve.mitre_exploits OWNER TO vulnfeed_ingest;

--
-- Name: mitre_exploits_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_exploits_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_exploits_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_exploits_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_exploits_id_seq OWNED BY cve.mitre_exploits.id;


--
-- Name: mitre_impact_description_supporting_media; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_impact_description_supporting_media (
    id bigint NOT NULL,
    mitre_impact_description_id bigint,
    type character varying(256),
    base64 boolean,
    value text
);


ALTER TABLE cve.mitre_impact_description_supporting_media OWNER TO vulnfeed_ingest;

--
-- Name: mitre_impact_description_supporting_media_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_impact_description_supporting_media_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_impact_description_supporting_media_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_impact_description_supporting_media_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_impact_description_supporting_media_id_seq OWNED BY cve.mitre_impact_description_supporting_media.id;


--
-- Name: mitre_impact_descriptions; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_impact_descriptions (
    id bigint NOT NULL,
    mitre_impact_id bigint,
    lang character varying(255),
    value text
);


ALTER TABLE cve.mitre_impact_descriptions OWNER TO vulnfeed_ingest;

--
-- Name: mitre_impact_descriptions_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_impact_descriptions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_impact_descriptions_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_impact_descriptions_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_impact_descriptions_id_seq OWNED BY cve.mitre_impact_descriptions.id;


--
-- Name: mitre_impacts; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_impacts (
    id bigint NOT NULL,
    mitre_container_id bigint,
    capec_id character varying(11)
);


ALTER TABLE cve.mitre_impacts OWNER TO vulnfeed_ingest;

--
-- Name: mitre_impacts_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_impacts_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_impacts_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_impacts_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_impacts_id_seq OWNED BY cve.mitre_impacts.id;


--
-- Name: mitre_metric_cvss2; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_metric_cvss2 (
    id bigint NOT NULL,
    mitre_metric_id bigint,
    vector_string character varying(255),
    access_vector character varying(255),
    access_complexity character varying(255),
    authentication character varying(255),
    confidentiality_impact character varying(255),
    integrity_impact character varying(255),
    availability_impact character varying(255),
    base_score numeric,
    severity character varying(255)
);


ALTER TABLE cve.mitre_metric_cvss2 OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_cvss2_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_metric_cvss2_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_metric_cvss2_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_cvss2_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_metric_cvss2_id_seq OWNED BY cve.mitre_metric_cvss2.id;


--
-- Name: mitre_metric_cvss30; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_metric_cvss30 (
    id bigint NOT NULL,
    mitre_metric_id bigint,
    vector_string character varying(255),
    attack_vector character varying(255),
    attack_complexity character varying(255),
    privileges_required character varying(255),
    user_interaction character varying(255),
    scope character varying(255),
    confidentiality_impact character varying(255),
    integrity_impact character varying(255),
    availability_impact character varying(255),
    base_score numeric,
    base_severity character varying(255),
    exploitability_score numeric,
    impact_score numeric
);


ALTER TABLE cve.mitre_metric_cvss30 OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_cvss30_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_metric_cvss30_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_metric_cvss30_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_cvss30_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_metric_cvss30_id_seq OWNED BY cve.mitre_metric_cvss30.id;


--
-- Name: mitre_metric_cvss31; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_metric_cvss31 (
    id bigint NOT NULL,
    mitre_metric_id bigint,
    vector_string character varying(255),
    attack_vector character varying(255),
    attack_complexity character varying(255),
    privileges_required character varying(255),
    user_interaction character varying(255),
    scope character varying(255),
    confidentiality_impact character varying(255),
    integrity_impact character varying(255),
    availability_impact character varying(255),
    base_score numeric,
    base_severity character varying(255),
    exploitability_score numeric,
    impact_score numeric
);


ALTER TABLE cve.mitre_metric_cvss31 OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_cvss31_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_metric_cvss31_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_metric_cvss31_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_cvss31_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_metric_cvss31_id_seq OWNED BY cve.mitre_metric_cvss31.id;


--
-- Name: mitre_metric_cvss40; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_metric_cvss40 (
    id bigint NOT NULL,
    mitre_metric_id bigint,
    vector_string character varying(255),
    base_score numeric,
    base_severity character varying(255),
    threat_score numeric,
    threat_severity character varying(255),
    environmental_score numeric,
    environmental_severity character varying(255)
);


ALTER TABLE cve.mitre_metric_cvss40 OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_cvss40_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_metric_cvss40_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_metric_cvss40_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_cvss40_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_metric_cvss40_id_seq OWNED BY cve.mitre_metric_cvss40.id;


--
-- Name: mitre_metric_kevs; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_metric_kevs (
    id bigint NOT NULL,
    mitre_metric_id bigint,
    date_added timestamp with time zone,
    reference character varying(255)
);


ALTER TABLE cve.mitre_metric_kevs OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_kevs_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_metric_kevs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_metric_kevs_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_kevs_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_metric_kevs_id_seq OWNED BY cve.mitre_metric_kevs.id;


--
-- Name: mitre_metric_others; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_metric_others (
    id bigint NOT NULL,
    mitre_metric_id bigint,
    type character varying(128),
    content text
);


ALTER TABLE cve.mitre_metric_others OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_others_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_metric_others_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_metric_others_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_others_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_metric_others_id_seq OWNED BY cve.mitre_metric_others.id;


--
-- Name: mitre_metric_scenarios; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_metric_scenarios (
    id bigint NOT NULL,
    mitre_metric_id bigint,
    lang character varying(255),
    value text
);


ALTER TABLE cve.mitre_metric_scenarios OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_scenarios_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_metric_scenarios_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_metric_scenarios_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_scenarios_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_metric_scenarios_id_seq OWNED BY cve.mitre_metric_scenarios.id;


--
-- Name: mitre_metric_ssvcs; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_metric_ssvcs (
    id bigint NOT NULL,
    mitre_metric_id bigint,
    role character varying(255),
    version character varying(255),
    "timestamp" timestamp with time zone,
    exploitation character varying(255),
    automatable character varying(255),
    technical_impact character varying(255)
);


ALTER TABLE cve.mitre_metric_ssvcs OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_ssvcs_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_metric_ssvcs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_metric_ssvcs_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metric_ssvcs_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_metric_ssvcs_id_seq OWNED BY cve.mitre_metric_ssvcs.id;


--
-- Name: mitre_metrics; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_metrics (
    id bigint NOT NULL,
    mitre_container_id bigint,
    format character varying(64)
);


ALTER TABLE cve.mitre_metrics OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metrics_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_metrics_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_metrics_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_metrics_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_metrics_id_seq OWNED BY cve.mitre_metrics.id;


--
-- Name: mitre_problem_type_description_references; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_problem_type_description_references (
    id bigint NOT NULL,
    mitre_problem_type_description_id bigint,
    link text,
    source character varying(255),
    tags character varying(255),
    name text
);


ALTER TABLE cve.mitre_problem_type_description_references OWNER TO vulnfeed_ingest;

--
-- Name: mitre_problem_type_description_references_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_problem_type_description_references_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_problem_type_description_references_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_problem_type_description_references_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_problem_type_description_references_id_seq OWNED BY cve.mitre_problem_type_description_references.id;


--
-- Name: mitre_problem_type_descriptions; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_problem_type_descriptions (
    id bigint NOT NULL,
    mitre_problem_type_id bigint,
    type character varying(255),
    lang character varying(128),
    description text,
    cwe_id character varying(9)
);


ALTER TABLE cve.mitre_problem_type_descriptions OWNER TO vulnfeed_ingest;

--
-- Name: mitre_problem_type_descriptions_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_problem_type_descriptions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_problem_type_descriptions_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_problem_type_descriptions_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_problem_type_descriptions_id_seq OWNED BY cve.mitre_problem_type_descriptions.id;


--
-- Name: mitre_problem_types; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_problem_types (
    id bigint NOT NULL,
    mitre_container_id bigint
);


ALTER TABLE cve.mitre_problem_types OWNER TO vulnfeed_ingest;

--
-- Name: mitre_problem_types_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_problem_types_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_problem_types_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_problem_types_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_problem_types_id_seq OWNED BY cve.mitre_problem_types.id;


--
-- Name: mitre_product_cpes; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_product_cpes (
    id bigint NOT NULL,
    mitre_product_id bigint,
    cpe text
);


ALTER TABLE cve.mitre_product_cpes OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_cpes_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_product_cpes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_product_cpes_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_cpes_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_product_cpes_id_seq OWNED BY cve.mitre_product_cpes.id;


--
-- Name: mitre_product_modules; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_product_modules (
    id bigint NOT NULL,
    mitre_product_id bigint,
    module text
);


ALTER TABLE cve.mitre_product_modules OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_modules_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_product_modules_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_product_modules_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_modules_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_product_modules_id_seq OWNED BY cve.mitre_product_modules.id;


--
-- Name: mitre_product_platforms; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_product_platforms (
    id bigint NOT NULL,
    mitre_product_id bigint,
    platform text
);


ALTER TABLE cve.mitre_product_platforms OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_platforms_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_product_platforms_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_product_platforms_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_platforms_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_product_platforms_id_seq OWNED BY cve.mitre_product_platforms.id;


--
-- Name: mitre_product_program_files; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_product_program_files (
    id bigint NOT NULL,
    mitre_product_id bigint,
    program_file text
);


ALTER TABLE cve.mitre_product_program_files OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_program_files_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_product_program_files_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_product_program_files_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_program_files_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_product_program_files_id_seq OWNED BY cve.mitre_product_program_files.id;


--
-- Name: mitre_product_program_routines; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_product_program_routines (
    id bigint NOT NULL,
    mitre_product_id bigint,
    name text
);


ALTER TABLE cve.mitre_product_program_routines OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_program_routines_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_product_program_routines_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_product_program_routines_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_program_routines_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_product_program_routines_id_seq OWNED BY cve.mitre_product_program_routines.id;


--
-- Name: mitre_product_version_changes; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_product_version_changes (
    id bigint NOT NULL,
    mitre_product_version_id bigint,
    at text,
    status character varying(255)
);


ALTER TABLE cve.mitre_product_version_changes OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_version_changes_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_product_version_changes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_product_version_changes_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_version_changes_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_product_version_changes_id_seq OWNED BY cve.mitre_product_version_changes.id;


--
-- Name: mitre_product_versions; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_product_versions (
    id bigint NOT NULL,
    mitre_product_id bigint,
    status character varying(255),
    version_type character varying(128),
    version text,
    less_than text,
    less_than_or_equal text
);


ALTER TABLE cve.mitre_product_versions OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_versions_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_product_versions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_product_versions_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_product_versions_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_product_versions_id_seq OWNED BY cve.mitre_product_versions.id;


--
-- Name: mitre_products; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_products (
    id bigint NOT NULL,
    mitre_container_id bigint,
    vendor text,
    product text,
    collection_url text,
    package_name text,
    repo text,
    default_status text
);


ALTER TABLE cve.mitre_products OWNER TO vulnfeed_ingest;

--
-- Name: mitre_products_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_products_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_products_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_products_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_products_id_seq OWNED BY cve.mitre_products.id;


--
-- Name: mitre_provider_metadata; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_provider_metadata (
    id bigint NOT NULL,
    mitre_container_id bigint,
    org_id character varying(255),
    short_name character varying(32),
    date_updated timestamp with time zone
);


ALTER TABLE cve.mitre_provider_metadata OWNER TO vulnfeed_ingest;

--
-- Name: mitre_provider_metadata_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_provider_metadata_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_provider_metadata_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_provider_metadata_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_provider_metadata_id_seq OWNED BY cve.mitre_provider_metadata.id;


--
-- Name: mitre_references; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_references (
    id bigint NOT NULL,
    mitre_container_id bigint,
    link text,
    source character varying(255),
    tags character varying(255),
    name text
);


ALTER TABLE cve.mitre_references OWNER TO vulnfeed_ingest;

--
-- Name: mitre_references_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_references_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_references_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_references_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_references_id_seq OWNED BY cve.mitre_references.id;


--
-- Name: mitre_solution_supporting_media; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_solution_supporting_media (
    id bigint NOT NULL,
    mitre_solution_id bigint,
    type character varying(256),
    base64 boolean,
    value text
);


ALTER TABLE cve.mitre_solution_supporting_media OWNER TO vulnfeed_ingest;

--
-- Name: mitre_solution_supporting_media_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_solution_supporting_media_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_solution_supporting_media_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_solution_supporting_media_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_solution_supporting_media_id_seq OWNED BY cve.mitre_solution_supporting_media.id;


--
-- Name: mitre_solutions; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_solutions (
    id bigint NOT NULL,
    mitre_container_id bigint,
    lang character varying(255),
    value text
);


ALTER TABLE cve.mitre_solutions OWNER TO vulnfeed_ingest;

--
-- Name: mitre_solutions_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_solutions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_solutions_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_solutions_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_solutions_id_seq OWNED BY cve.mitre_solutions.id;


--
-- Name: mitre_tags; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_tags (
    id bigint NOT NULL,
    mitre_container_id bigint,
    tag character varying(255)
);


ALTER TABLE cve.mitre_tags OWNER TO vulnfeed_ingest;

--
-- Name: mitre_tags_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_tags_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_tags_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_tags_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_tags_id_seq OWNED BY cve.mitre_tags.id;


--
-- Name: mitre_taxonomy_mappings; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_taxonomy_mappings (
    id bigint NOT NULL,
    mitre_container_id bigint,
    taxonomy_version character varying(128),
    taxonomy_name character varying(128)
);


ALTER TABLE cve.mitre_taxonomy_mappings OWNER TO vulnfeed_ingest;

--
-- Name: mitre_taxonomy_mappings_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_taxonomy_mappings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_taxonomy_mappings_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_taxonomy_mappings_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_taxonomy_mappings_id_seq OWNED BY cve.mitre_taxonomy_mappings.id;


--
-- Name: mitre_taxonomy_relations; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_taxonomy_relations (
    id bigint NOT NULL,
    mitre_taxonomy_mapping_id bigint,
    taxonomy_id text,
    relationship_name character varying(128),
    relationship_value text
);


ALTER TABLE cve.mitre_taxonomy_relations OWNER TO vulnfeed_ingest;

--
-- Name: mitre_taxonomy_relations_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_taxonomy_relations_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_taxonomy_relations_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_taxonomy_relations_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_taxonomy_relations_id_seq OWNED BY cve.mitre_taxonomy_relations.id;


--
-- Name: mitre_timelines; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_timelines (
    id bigint NOT NULL,
    mitre_container_id bigint,
    "time" timestamp with time zone,
    lang character varying(255),
    value text
);


ALTER TABLE cve.mitre_timelines OWNER TO vulnfeed_ingest;

--
-- Name: mitre_timelines_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_timelines_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_timelines_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_timelines_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_timelines_id_seq OWNED BY cve.mitre_timelines.id;


--
-- Name: mitre_workaround_supporting_media; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_workaround_supporting_media (
    id bigint NOT NULL,
    mitre_workaround_id bigint,
    type character varying(256),
    base64 boolean,
    value text
);


ALTER TABLE cve.mitre_workaround_supporting_media OWNER TO vulnfeed_ingest;

--
-- Name: mitre_workaround_supporting_media_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_workaround_supporting_media_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_workaround_supporting_media_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_workaround_supporting_media_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_workaround_supporting_media_id_seq OWNED BY cve.mitre_workaround_supporting_media.id;


--
-- Name: mitre_workarounds; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitre_workarounds (
    id bigint NOT NULL,
    mitre_container_id bigint,
    lang character varying(255),
    value text
);


ALTER TABLE cve.mitre_workarounds OWNER TO vulnfeed_ingest;

--
-- Name: mitre_workarounds_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitre_workarounds_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitre_workarounds_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitre_workarounds_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitre_workarounds_id_seq OWNED BY cve.mitre_workarounds.id;


--
-- Name: mitres; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.mitres (
    id bigint NOT NULL,
    data_type character varying(255),
    data_version character varying(255)
);


ALTER TABLE cve.mitres OWNER TO vulnfeed_ingest;

--
-- Name: mitres_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.mitres_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.mitres_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: mitres_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.mitres_id_seq OWNED BY cve.mitres.id;


--
-- Name: nvd_certs; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.nvd_certs (
    id bigint NOT NULL,
    nvd_id bigint,
    title text,
    link text
);


ALTER TABLE cve.nvd_certs OWNER TO vulnfeed_ingest;

--
-- Name: nvd_certs_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.nvd_certs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.nvd_certs_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: nvd_certs_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.nvd_certs_id_seq OWNED BY cve.nvd_certs.id;


--
-- Name: nvd_cpes; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.nvd_cpes (
    id bigint NOT NULL,
    nvd_id bigint,
    uri character varying(255),
    formatted_string character varying(255),
    well_formed_name text,
    part character varying(255),
    vendor character varying(255),
    product character varying(255),
    version character varying(255),
    update character varying(255),
    edition character varying(255),
    language character varying(255),
    software_edition character varying(255),
    target_sw character varying(255),
    target_hw character varying(255),
    other character varying(255),
    version_start_excluding character varying(255),
    version_start_including character varying(255),
    version_end_excluding character varying(255),
    version_end_including character varying(255)
);


ALTER TABLE cve.nvd_cpes OWNER TO vulnfeed_ingest;

--
-- Name: nvd_cpes_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.nvd_cpes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.nvd_cpes_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: nvd_cpes_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.nvd_cpes_id_seq OWNED BY cve.nvd_cpes.id;


--
-- Name: nvd_cvss2_extras; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.nvd_cvss2_extras (
    id bigint NOT NULL,
    nvd_id bigint,
    source text,
    type character varying(255),
    vector_string character varying(255),
    access_vector character varying(255),
    access_complexity character varying(255),
    authentication character varying(255),
    confidentiality_impact character varying(255),
    integrity_impact character varying(255),
    availability_impact character varying(255),
    base_score numeric,
    severity character varying(255),
    exploitability_score numeric,
    impact_score numeric,
    obtain_all_privilege boolean,
    obtain_user_privilege boolean,
    obtain_other_privilege boolean,
    user_interaction_required boolean
);


ALTER TABLE cve.nvd_cvss2_extras OWNER TO vulnfeed_ingest;

--
-- Name: nvd_cvss2_extras_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.nvd_cvss2_extras_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.nvd_cvss2_extras_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: nvd_cvss2_extras_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.nvd_cvss2_extras_id_seq OWNED BY cve.nvd_cvss2_extras.id;


--
-- Name: nvd_cvss3; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.nvd_cvss3 (
    id bigint NOT NULL,
    nvd_id bigint,
    source text,
    type character varying(255),
    vector_string character varying(255),
    attack_vector character varying(255),
    attack_complexity character varying(255),
    privileges_required character varying(255),
    user_interaction character varying(255),
    scope character varying(255),
    confidentiality_impact character varying(255),
    integrity_impact character varying(255),
    availability_impact character varying(255),
    base_score numeric,
    base_severity character varying(255),
    exploitability_score numeric,
    impact_score numeric
);


ALTER TABLE cve.nvd_cvss3 OWNER TO vulnfeed_ingest;

--
-- Name: nvd_cvss3_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.nvd_cvss3_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.nvd_cvss3_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: nvd_cvss3_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.nvd_cvss3_id_seq OWNED BY cve.nvd_cvss3.id;


--
-- Name: nvd_cvss40; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.nvd_cvss40 (
    id bigint NOT NULL,
    nvd_id bigint,
    source text,
    type character varying(255),
    vector_string character varying(255),
    base_score numeric,
    base_severity character varying(255),
    threat_score numeric,
    threat_severity character varying(255),
    environmental_score numeric,
    environmental_severity character varying(255)
);


ALTER TABLE cve.nvd_cvss40 OWNER TO vulnfeed_ingest;

--
-- Name: nvd_cvss40_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.nvd_cvss40_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.nvd_cvss40_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: nvd_cvss40_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.nvd_cvss40_id_seq OWNED BY cve.nvd_cvss40.id;


--
-- Name: nvd_cwes; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.nvd_cwes (
    id bigint NOT NULL,
    nvd_id bigint,
    source text,
    type character varying(255),
    cwe_id character varying(255)
);


ALTER TABLE cve.nvd_cwes OWNER TO vulnfeed_ingest;

--
-- Name: nvd_cwes_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.nvd_cwes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.nvd_cwes_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: nvd_cwes_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.nvd_cwes_id_seq OWNED BY cve.nvd_cwes.id;


--
-- Name: nvd_descriptions; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.nvd_descriptions (
    id bigint NOT NULL,
    nvd_id bigint,
    lang character varying(255),
    value text
);


ALTER TABLE cve.nvd_descriptions OWNER TO vulnfeed_ingest;

--
-- Name: nvd_descriptions_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.nvd_descriptions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.nvd_descriptions_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: nvd_descriptions_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.nvd_descriptions_id_seq OWNED BY cve.nvd_descriptions.id;


--
-- Name: nvd_env_cpes; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.nvd_env_cpes (
    id bigint NOT NULL,
    nvd_cpe_id bigint,
    uri character varying(255),
    formatted_string character varying(255),
    well_formed_name text,
    part character varying(255),
    vendor character varying(255),
    product character varying(255),
    version character varying(255),
    update character varying(255),
    edition character varying(255),
    language character varying(255),
    software_edition character varying(255),
    target_sw character varying(255),
    target_hw character varying(255),
    other character varying(255),
    version_start_excluding character varying(255),
    version_start_including character varying(255),
    version_end_excluding character varying(255),
    version_end_including character varying(255)
);


ALTER TABLE cve.nvd_env_cpes OWNER TO vulnfeed_ingest;

--
-- Name: nvd_env_cpes_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.nvd_env_cpes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.nvd_env_cpes_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: nvd_env_cpes_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.nvd_env_cpes_id_seq OWNED BY cve.nvd_env_cpes.id;


--
-- Name: nvd_references; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.nvd_references (
    id bigint NOT NULL,
    nvd_id bigint,
    link text,
    source character varying(255),
    tags character varying(255),
    name text
);


ALTER TABLE cve.nvd_references OWNER TO vulnfeed_ingest;

--
-- Name: nvd_references_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.nvd_references_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.nvd_references_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: nvd_references_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.nvd_references_id_seq OWNED BY cve.nvd_references.id;


--
-- Name: nvds; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.nvds (
    id bigint NOT NULL,
    cve_id character varying(255),
    published_date timestamp with time zone,
    last_modified_date timestamp with time zone
);


ALTER TABLE cve.nvds OWNER TO vulnfeed_ingest;

--
-- Name: nvds_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.nvds_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.nvds_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: nvds_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.nvds_id_seq OWNED BY cve.nvds.id;


--
-- Name: paloalto_configurations; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.paloalto_configurations (
    id bigint NOT NULL,
    paloalto_id bigint,
    configuration text
);


ALTER TABLE cve.paloalto_configurations OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_configurations_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.paloalto_configurations_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.paloalto_configurations_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_configurations_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.paloalto_configurations_id_seq OWNED BY cve.paloalto_configurations.id;


--
-- Name: paloalto_cvss3; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.paloalto_cvss3 (
    id bigint NOT NULL,
    paloalto_id bigint,
    vector_string character varying(255),
    attack_vector character varying(255),
    attack_complexity character varying(255),
    privileges_required character varying(255),
    user_interaction character varying(255),
    scope character varying(255),
    confidentiality_impact character varying(255),
    integrity_impact character varying(255),
    availability_impact character varying(255),
    base_score numeric,
    base_severity character varying(255),
    exploitability_score numeric,
    impact_score numeric
);


ALTER TABLE cve.paloalto_cvss3 OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_cvss3_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.paloalto_cvss3_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.paloalto_cvss3_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_cvss3_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.paloalto_cvss3_id_seq OWNED BY cve.paloalto_cvss3.id;


--
-- Name: paloalto_cvss40; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.paloalto_cvss40 (
    id bigint NOT NULL,
    paloalto_id bigint,
    vector_string character varying(255),
    base_score numeric,
    base_severity character varying(255),
    threat_score numeric,
    threat_severity character varying(255),
    environmental_score numeric,
    environmental_severity character varying(255)
);


ALTER TABLE cve.paloalto_cvss40 OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_cvss40_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.paloalto_cvss40_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.paloalto_cvss40_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_cvss40_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.paloalto_cvss40_id_seq OWNED BY cve.paloalto_cvss40.id;


--
-- Name: paloalto_descriptions; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.paloalto_descriptions (
    id bigint NOT NULL,
    paloalto_id bigint,
    description text
);


ALTER TABLE cve.paloalto_descriptions OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_descriptions_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.paloalto_descriptions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.paloalto_descriptions_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_descriptions_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.paloalto_descriptions_id_seq OWNED BY cve.paloalto_descriptions.id;


--
-- Name: paloalto_exploits; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.paloalto_exploits (
    id bigint NOT NULL,
    paloalto_id bigint,
    exploit text
);


ALTER TABLE cve.paloalto_exploits OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_exploits_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.paloalto_exploits_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.paloalto_exploits_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_exploits_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.paloalto_exploits_id_seq OWNED BY cve.paloalto_exploits.id;


--
-- Name: paloalto_impacts; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.paloalto_impacts (
    id bigint NOT NULL,
    paloalto_id bigint,
    capec_id character varying(11)
);


ALTER TABLE cve.paloalto_impacts OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_impacts_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.paloalto_impacts_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.paloalto_impacts_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_impacts_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.paloalto_impacts_id_seq OWNED BY cve.paloalto_impacts.id;


--
-- Name: paloalto_problem_types; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.paloalto_problem_types (
    id bigint NOT NULL,
    paloalto_id bigint,
    cwe_id character varying(255)
);


ALTER TABLE cve.paloalto_problem_types OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_problem_types_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.paloalto_problem_types_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.paloalto_problem_types_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_problem_types_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.paloalto_problem_types_id_seq OWNED BY cve.paloalto_problem_types.id;


--
-- Name: paloalto_products; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.paloalto_products (
    id bigint NOT NULL,
    paloalto_id bigint,
    uri character varying(255),
    formatted_string character varying(255),
    well_formed_name text,
    part character varying(255),
    vendor character varying(255),
    product character varying(255),
    version character varying(255),
    update character varying(255),
    edition character varying(255),
    language character varying(255),
    software_edition character varying(255),
    target_sw character varying(255),
    target_hw character varying(255),
    other character varying(255),
    version_start_excluding character varying(255),
    version_start_including character varying(255),
    version_end_excluding character varying(255),
    version_end_including character varying(255)
);


ALTER TABLE cve.paloalto_products OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_products_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.paloalto_products_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.paloalto_products_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_products_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.paloalto_products_id_seq OWNED BY cve.paloalto_products.id;


--
-- Name: paloalto_references; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.paloalto_references (
    id bigint NOT NULL,
    paloalto_id bigint,
    link text,
    source character varying(255),
    tags character varying(255),
    name text
);


ALTER TABLE cve.paloalto_references OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_references_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.paloalto_references_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.paloalto_references_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_references_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.paloalto_references_id_seq OWNED BY cve.paloalto_references.id;


--
-- Name: paloalto_solutions; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.paloalto_solutions (
    id bigint NOT NULL,
    paloalto_id bigint,
    solution text
);


ALTER TABLE cve.paloalto_solutions OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_solutions_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.paloalto_solutions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.paloalto_solutions_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_solutions_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.paloalto_solutions_id_seq OWNED BY cve.paloalto_solutions.id;


--
-- Name: paloalto_workarounds; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.paloalto_workarounds (
    id bigint NOT NULL,
    paloalto_id bigint,
    workaround text
);


ALTER TABLE cve.paloalto_workarounds OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_workarounds_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.paloalto_workarounds_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.paloalto_workarounds_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: paloalto_workarounds_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.paloalto_workarounds_id_seq OWNED BY cve.paloalto_workarounds.id;


--
-- Name: paloaltos; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.paloaltos (
    id bigint NOT NULL,
    advisory_id character varying(255),
    cve_id character varying(255),
    title character varying(256),
    date_public timestamp with time zone
);


ALTER TABLE cve.paloaltos OWNER TO vulnfeed_ingest;

--
-- Name: paloaltos_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.paloaltos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.paloaltos_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: paloaltos_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.paloaltos_id_seq OWNED BY cve.paloaltos.id;


--
-- Name: vulncheck_certs; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.vulncheck_certs (
    id bigint NOT NULL,
    vulncheck_id bigint,
    title text,
    link text
);


ALTER TABLE cve.vulncheck_certs OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_certs_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.vulncheck_certs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.vulncheck_certs_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_certs_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.vulncheck_certs_id_seq OWNED BY cve.vulncheck_certs.id;


--
-- Name: vulncheck_cpes; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.vulncheck_cpes (
    id bigint NOT NULL,
    vulncheck_id bigint,
    uri character varying(255),
    formatted_string character varying(255),
    well_formed_name text,
    part character varying(255),
    vendor character varying(255),
    product character varying(255),
    version character varying(255),
    update character varying(255),
    edition character varying(255),
    language character varying(255),
    software_edition character varying(255),
    target_sw character varying(255),
    target_hw character varying(255),
    other character varying(255),
    version_start_excluding character varying(255),
    version_start_including character varying(255),
    version_end_excluding character varying(255),
    version_end_including character varying(255)
);


ALTER TABLE cve.vulncheck_cpes OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_cpes_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.vulncheck_cpes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.vulncheck_cpes_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_cpes_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.vulncheck_cpes_id_seq OWNED BY cve.vulncheck_cpes.id;


--
-- Name: vulncheck_cvss2_extras; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.vulncheck_cvss2_extras (
    id bigint NOT NULL,
    vulncheck_id bigint,
    source text,
    type character varying(255),
    vector_string character varying(255),
    access_vector character varying(255),
    access_complexity character varying(255),
    authentication character varying(255),
    confidentiality_impact character varying(255),
    integrity_impact character varying(255),
    availability_impact character varying(255),
    base_score numeric,
    severity character varying(255),
    exploitability_score numeric,
    impact_score numeric,
    obtain_all_privilege boolean,
    obtain_user_privilege boolean,
    obtain_other_privilege boolean,
    user_interaction_required boolean
);


ALTER TABLE cve.vulncheck_cvss2_extras OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_cvss2_extras_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.vulncheck_cvss2_extras_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.vulncheck_cvss2_extras_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_cvss2_extras_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.vulncheck_cvss2_extras_id_seq OWNED BY cve.vulncheck_cvss2_extras.id;


--
-- Name: vulncheck_cvss3; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.vulncheck_cvss3 (
    id bigint NOT NULL,
    vulncheck_id bigint,
    source text,
    type character varying(255),
    vector_string character varying(255),
    attack_vector character varying(255),
    attack_complexity character varying(255),
    privileges_required character varying(255),
    user_interaction character varying(255),
    scope character varying(255),
    confidentiality_impact character varying(255),
    integrity_impact character varying(255),
    availability_impact character varying(255),
    base_score numeric,
    base_severity character varying(255),
    exploitability_score numeric,
    impact_score numeric
);


ALTER TABLE cve.vulncheck_cvss3 OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_cvss3_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.vulncheck_cvss3_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.vulncheck_cvss3_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_cvss3_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.vulncheck_cvss3_id_seq OWNED BY cve.vulncheck_cvss3.id;


--
-- Name: vulncheck_cvss40; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.vulncheck_cvss40 (
    id bigint NOT NULL,
    vulncheck_id bigint,
    source text,
    type character varying(255),
    vector_string character varying(255),
    base_score numeric,
    base_severity character varying(255),
    threat_score numeric,
    threat_severity character varying(255),
    environmental_score numeric,
    environmental_severity character varying(255)
);


ALTER TABLE cve.vulncheck_cvss40 OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_cvss40_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.vulncheck_cvss40_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.vulncheck_cvss40_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_cvss40_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.vulncheck_cvss40_id_seq OWNED BY cve.vulncheck_cvss40.id;


--
-- Name: vulncheck_cwes; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.vulncheck_cwes (
    id bigint NOT NULL,
    vulncheck_id bigint,
    source text,
    type character varying(255),
    cwe_id character varying(255)
);


ALTER TABLE cve.vulncheck_cwes OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_cwes_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.vulncheck_cwes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.vulncheck_cwes_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_cwes_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.vulncheck_cwes_id_seq OWNED BY cve.vulncheck_cwes.id;


--
-- Name: vulncheck_descriptions; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.vulncheck_descriptions (
    id bigint NOT NULL,
    vulncheck_id bigint,
    lang character varying(255),
    value text
);


ALTER TABLE cve.vulncheck_descriptions OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_descriptions_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.vulncheck_descriptions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.vulncheck_descriptions_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_descriptions_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.vulncheck_descriptions_id_seq OWNED BY cve.vulncheck_descriptions.id;


--
-- Name: vulncheck_references; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.vulncheck_references (
    id bigint NOT NULL,
    vulncheck_id bigint,
    link text,
    source character varying(255),
    tags character varying(255),
    name text
);


ALTER TABLE cve.vulncheck_references OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_references_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.vulncheck_references_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.vulncheck_references_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: vulncheck_references_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.vulncheck_references_id_seq OWNED BY cve.vulncheck_references.id;


--
-- Name: vulnchecks; Type: TABLE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE TABLE cve.vulnchecks (
    id bigint NOT NULL,
    cve_id character varying(255),
    published_date timestamp with time zone,
    last_modified_date timestamp with time zone
);


ALTER TABLE cve.vulnchecks OWNER TO vulnfeed_ingest;

--
-- Name: vulnchecks_id_seq; Type: SEQUENCE; Schema: cve; Owner: vulnfeed_ingest
--

CREATE SEQUENCE cve.vulnchecks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE cve.vulnchecks_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: vulnchecks_id_seq; Type: SEQUENCE OWNED BY; Schema: cve; Owner: vulnfeed_ingest
--

ALTER SEQUENCE cve.vulnchecks_id_seq OWNED BY cve.vulnchecks.id;


--
-- Name: source_status; Type: TABLE; Schema: meta; Owner: vulnfeed_ingest
--

CREATE TABLE meta.source_status (
    source text NOT NULL,
    feed text DEFAULT ''::text NOT NULL,
    release text DEFAULT ''::text NOT NULL,
    last_attempt_at timestamp with time zone NOT NULL,
    last_success_at timestamp with time zone,
    last_error text,
    upstream_version text DEFAULT ''::text NOT NULL
);


ALTER TABLE meta.source_status OWNER TO vulnfeed_ingest;

--
-- Name: kb_supersedence; Type: TABLE; Schema: msrc; Owner: vulnfeed_ingest
--

CREATE TABLE msrc.kb_supersedence (
    kb_id text NOT NULL,
    superseded_by text[] NOT NULL
);


ALTER TABLE msrc.kb_supersedence OWNER TO vulnfeed_ingest;

--
-- Name: load_meta; Type: TABLE; Schema: msrc; Owner: vulnfeed_ingest
--

CREATE TABLE msrc.load_meta (
    singleton boolean DEFAULT true NOT NULL,
    commit_sha text NOT NULL,
    loaded_at timestamp with time zone NOT NULL,
    code_version text DEFAULT ''::text NOT NULL,
    schema_version integer DEFAULT 0 NOT NULL,
    CONSTRAINT load_meta_singleton_check CHECK (singleton)
);


ALTER TABLE msrc.load_meta OWNER TO vulnfeed_ingest;

--
-- Name: schema_migrations; Type: TABLE; Schema: msrc; Owner: vulnfeed_ingest
--

CREATE TABLE msrc.schema_migrations (
    version integer NOT NULL,
    applied_at timestamp with time zone NOT NULL
);


ALTER TABLE msrc.schema_migrations OWNER TO vulnfeed_ingest;

--
-- Name: vulnerabilities; Type: TABLE; Schema: msrc; Owner: vulnfeed_ingest
--

CREATE TABLE msrc.vulnerabilities (
    cve_id text NOT NULL,
    record jsonb NOT NULL
);


ALTER TABLE msrc.vulnerabilities OWNER TO vulnfeed_ingest;

--
-- Name: advisories; Type: TABLE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE TABLE oval.advisories (
    id bigint NOT NULL,
    definition_id bigint,
    severity character varying(255),
    affected_repository character varying(255),
    issued timestamp with time zone,
    updated timestamp with time zone
);


ALTER TABLE oval.advisories OWNER TO vulnfeed_ingest;

--
-- Name: advisories_id_seq; Type: SEQUENCE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE SEQUENCE oval.advisories_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE oval.advisories_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: advisories_id_seq; Type: SEQUENCE OWNED BY; Schema: oval; Owner: vulnfeed_ingest
--

ALTER SEQUENCE oval.advisories_id_seq OWNED BY oval.advisories.id;


--
-- Name: bugzillas; Type: TABLE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE TABLE oval.bugzillas (
    id bigint NOT NULL,
    advisory_id bigint,
    bugzilla_id character varying(255),
    url character varying(255),
    title character varying(255)
);


ALTER TABLE oval.bugzillas OWNER TO vulnfeed_ingest;

--
-- Name: bugzillas_id_seq; Type: SEQUENCE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE SEQUENCE oval.bugzillas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE oval.bugzillas_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: bugzillas_id_seq; Type: SEQUENCE OWNED BY; Schema: oval; Owner: vulnfeed_ingest
--

ALTER SEQUENCE oval.bugzillas_id_seq OWNED BY oval.bugzillas.id;


--
-- Name: components; Type: TABLE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE TABLE oval.components (
    id bigint NOT NULL,
    resolution_id bigint,
    component character varying(255)
);


ALTER TABLE oval.components OWNER TO vulnfeed_ingest;

--
-- Name: components_id_seq; Type: SEQUENCE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE SEQUENCE oval.components_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE oval.components_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: components_id_seq; Type: SEQUENCE OWNED BY; Schema: oval; Owner: vulnfeed_ingest
--

ALTER SEQUENCE oval.components_id_seq OWNED BY oval.components.id;


--
-- Name: cpes; Type: TABLE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE TABLE oval.cpes (
    id bigint NOT NULL,
    advisory_id bigint,
    cpe character varying(255)
);


ALTER TABLE oval.cpes OWNER TO vulnfeed_ingest;

--
-- Name: cpes_id_seq; Type: SEQUENCE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE SEQUENCE oval.cpes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE oval.cpes_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: cpes_id_seq; Type: SEQUENCE OWNED BY; Schema: oval; Owner: vulnfeed_ingest
--

ALTER SEQUENCE oval.cpes_id_seq OWNED BY oval.cpes.id;


--
-- Name: cves; Type: TABLE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE TABLE oval.cves (
    id bigint NOT NULL,
    advisory_id bigint,
    cve_id character varying(255),
    cvss2 character varying(255),
    cvss3 character varying(255),
    cwe character varying(255),
    impact character varying(255),
    href character varying(255),
    public character varying(255)
);


ALTER TABLE oval.cves OWNER TO vulnfeed_ingest;

--
-- Name: cves_id_seq; Type: SEQUENCE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE SEQUENCE oval.cves_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE oval.cves_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: cves_id_seq; Type: SEQUENCE OWNED BY; Schema: oval; Owner: vulnfeed_ingest
--

ALTER SEQUENCE oval.cves_id_seq OWNED BY oval.cves.id;


--
-- Name: debians; Type: TABLE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE TABLE oval.debians (
    id bigint NOT NULL,
    definition_id bigint,
    dsa character varying(255),
    more_info text,
    date timestamp with time zone
);


ALTER TABLE oval.debians OWNER TO vulnfeed_ingest;

--
-- Name: debians_id_seq; Type: SEQUENCE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE SEQUENCE oval.debians_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE oval.debians_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: debians_id_seq; Type: SEQUENCE OWNED BY; Schema: oval; Owner: vulnfeed_ingest
--

ALTER SEQUENCE oval.debians_id_seq OWNED BY oval.debians.id;


--
-- Name: definitions; Type: TABLE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE TABLE oval.definitions (
    id bigint NOT NULL,
    root_id bigint,
    definition_id character varying(255),
    title text,
    description text
);


ALTER TABLE oval.definitions OWNER TO vulnfeed_ingest;

--
-- Name: definitions_id_seq; Type: SEQUENCE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE SEQUENCE oval.definitions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE oval.definitions_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: definitions_id_seq; Type: SEQUENCE OWNED BY; Schema: oval; Owner: vulnfeed_ingest
--

ALTER SEQUENCE oval.definitions_id_seq OWNED BY oval.definitions.id;


--
-- Name: fetch_meta; Type: TABLE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE TABLE oval.fetch_meta (
    id bigint NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    goval_dict_revision text,
    schema_version bigint,
    last_fetched_at timestamp with time zone
);


ALTER TABLE oval.fetch_meta OWNER TO vulnfeed_ingest;

--
-- Name: fetch_meta_id_seq; Type: SEQUENCE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE SEQUENCE oval.fetch_meta_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE oval.fetch_meta_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: fetch_meta_id_seq; Type: SEQUENCE OWNED BY; Schema: oval; Owner: vulnfeed_ingest
--

ALTER SEQUENCE oval.fetch_meta_id_seq OWNED BY oval.fetch_meta.id;


--
-- Name: packages; Type: TABLE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE TABLE oval.packages (
    id bigint NOT NULL,
    definition_id bigint,
    name text,
    version character varying(255),
    arch character varying(255),
    not_fixed_yet boolean,
    modularity_label character varying(255)
);


ALTER TABLE oval.packages OWNER TO vulnfeed_ingest;

--
-- Name: packages_id_seq; Type: SEQUENCE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE SEQUENCE oval.packages_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE oval.packages_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: packages_id_seq; Type: SEQUENCE OWNED BY; Schema: oval; Owner: vulnfeed_ingest
--

ALTER SEQUENCE oval.packages_id_seq OWNED BY oval.packages.id;


--
-- Name: references; Type: TABLE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE TABLE oval."references" (
    id bigint NOT NULL,
    definition_id bigint,
    source character varying(255),
    ref_id character varying(255),
    ref_url text
);


ALTER TABLE oval."references" OWNER TO vulnfeed_ingest;

--
-- Name: references_id_seq; Type: SEQUENCE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE SEQUENCE oval.references_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE oval.references_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: references_id_seq; Type: SEQUENCE OWNED BY; Schema: oval; Owner: vulnfeed_ingest
--

ALTER SEQUENCE oval.references_id_seq OWNED BY oval."references".id;


--
-- Name: resolutions; Type: TABLE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE TABLE oval.resolutions (
    id bigint NOT NULL,
    advisory_id bigint,
    state character varying(255)
);


ALTER TABLE oval.resolutions OWNER TO vulnfeed_ingest;

--
-- Name: resolutions_id_seq; Type: SEQUENCE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE SEQUENCE oval.resolutions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE oval.resolutions_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: resolutions_id_seq; Type: SEQUENCE OWNED BY; Schema: oval; Owner: vulnfeed_ingest
--

ALTER SEQUENCE oval.resolutions_id_seq OWNED BY oval.resolutions.id;


--
-- Name: roots; Type: TABLE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE TABLE oval.roots (
    id bigint NOT NULL,
    family character varying(255),
    os_version character varying(255),
    "timestamp" timestamp with time zone
);


ALTER TABLE oval.roots OWNER TO vulnfeed_ingest;

--
-- Name: roots_id_seq; Type: SEQUENCE; Schema: oval; Owner: vulnfeed_ingest
--

CREATE SEQUENCE oval.roots_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE oval.roots_id_seq OWNER TO vulnfeed_ingest;

--
-- Name: roots_id_seq; Type: SEQUENCE OWNED BY; Schema: oval; Owner: vulnfeed_ingest
--

ALTER SEQUENCE oval.roots_id_seq OWNED BY oval.roots.id;


--
-- Name: categorized_cpes id; Type: DEFAULT; Schema: cpe; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cpe.categorized_cpes ALTER COLUMN id SET DEFAULT nextval('cpe.categorized_cpes_id_seq'::regclass);


--
-- Name: fetch_meta id; Type: DEFAULT; Schema: cpe; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cpe.fetch_meta ALTER COLUMN id SET DEFAULT nextval('cpe.fetch_meta_id_seq'::regclass);


--
-- Name: cisco_bug_ids id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.cisco_bug_ids ALTER COLUMN id SET DEFAULT nextval('cve.cisco_bug_ids_id_seq'::regclass);


--
-- Name: cisco_cwe_ids id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.cisco_cwe_ids ALTER COLUMN id SET DEFAULT nextval('cve.cisco_cwe_ids_id_seq'::regclass);


--
-- Name: cisco_products id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.cisco_products ALTER COLUMN id SET DEFAULT nextval('cve.cisco_products_id_seq'::regclass);


--
-- Name: cisco_references id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.cisco_references ALTER COLUMN id SET DEFAULT nextval('cve.cisco_references_id_seq'::regclass);


--
-- Name: ciscos id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.ciscos ALTER COLUMN id SET DEFAULT nextval('cve.ciscos_id_seq'::regclass);


--
-- Name: euvd_aliases id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.euvd_aliases ALTER COLUMN id SET DEFAULT nextval('cve.euvd_aliases_id_seq'::regclass);


--
-- Name: euvd_references id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.euvd_references ALTER COLUMN id SET DEFAULT nextval('cve.euvd_references_id_seq'::regclass);


--
-- Name: euvds id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.euvds ALTER COLUMN id SET DEFAULT nextval('cve.euvds_id_seq'::regclass);


--
-- Name: fetch_meta id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.fetch_meta ALTER COLUMN id SET DEFAULT nextval('cve.fetch_meta_id_seq'::regclass);


--
-- Name: fortinet_cpes id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.fortinet_cpes ALTER COLUMN id SET DEFAULT nextval('cve.fortinet_cpes_id_seq'::regclass);


--
-- Name: fortinet_cvss3 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.fortinet_cvss3 ALTER COLUMN id SET DEFAULT nextval('cve.fortinet_cvss3_id_seq'::regclass);


--
-- Name: fortinet_cwes id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.fortinet_cwes ALTER COLUMN id SET DEFAULT nextval('cve.fortinet_cwes_id_seq'::regclass);


--
-- Name: fortinet_references id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.fortinet_references ALTER COLUMN id SET DEFAULT nextval('cve.fortinet_references_id_seq'::regclass);


--
-- Name: fortinets id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.fortinets ALTER COLUMN id SET DEFAULT nextval('cve.fortinets_id_seq'::regclass);


--
-- Name: jvn_certs id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.jvn_certs ALTER COLUMN id SET DEFAULT nextval('cve.jvn_certs_id_seq'::regclass);


--
-- Name: jvn_cpes id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.jvn_cpes ALTER COLUMN id SET DEFAULT nextval('cve.jvn_cpes_id_seq'::regclass);


--
-- Name: jvn_cvss2 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.jvn_cvss2 ALTER COLUMN id SET DEFAULT nextval('cve.jvn_cvss2_id_seq'::regclass);


--
-- Name: jvn_cvss3 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.jvn_cvss3 ALTER COLUMN id SET DEFAULT nextval('cve.jvn_cvss3_id_seq'::regclass);


--
-- Name: jvn_references id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.jvn_references ALTER COLUMN id SET DEFAULT nextval('cve.jvn_references_id_seq'::regclass);


--
-- Name: jvns id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.jvns ALTER COLUMN id SET DEFAULT nextval('cve.jvns_id_seq'::regclass);


--
-- Name: mitre_configuration_supporting_media id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_configuration_supporting_media ALTER COLUMN id SET DEFAULT nextval('cve.mitre_configuration_supporting_media_id_seq'::regclass);


--
-- Name: mitre_configurations id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_configurations ALTER COLUMN id SET DEFAULT nextval('cve.mitre_configurations_id_seq'::regclass);


--
-- Name: mitre_containers id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_containers ALTER COLUMN id SET DEFAULT nextval('cve.mitre_containers_id_seq'::regclass);


--
-- Name: mitre_credits id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_credits ALTER COLUMN id SET DEFAULT nextval('cve.mitre_credits_id_seq'::regclass);


--
-- Name: mitre_cve_metadata id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_cve_metadata ALTER COLUMN id SET DEFAULT nextval('cve.mitre_cve_metadata_id_seq'::regclass);


--
-- Name: mitre_description_supporting_media id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_description_supporting_media ALTER COLUMN id SET DEFAULT nextval('cve.mitre_description_supporting_media_id_seq'::regclass);


--
-- Name: mitre_descriptions id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_descriptions ALTER COLUMN id SET DEFAULT nextval('cve.mitre_descriptions_id_seq'::regclass);


--
-- Name: mitre_exploit_supporting_media id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_exploit_supporting_media ALTER COLUMN id SET DEFAULT nextval('cve.mitre_exploit_supporting_media_id_seq'::regclass);


--
-- Name: mitre_exploits id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_exploits ALTER COLUMN id SET DEFAULT nextval('cve.mitre_exploits_id_seq'::regclass);


--
-- Name: mitre_impact_description_supporting_media id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_impact_description_supporting_media ALTER COLUMN id SET DEFAULT nextval('cve.mitre_impact_description_supporting_media_id_seq'::regclass);


--
-- Name: mitre_impact_descriptions id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_impact_descriptions ALTER COLUMN id SET DEFAULT nextval('cve.mitre_impact_descriptions_id_seq'::regclass);


--
-- Name: mitre_impacts id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_impacts ALTER COLUMN id SET DEFAULT nextval('cve.mitre_impacts_id_seq'::regclass);


--
-- Name: mitre_metric_cvss2 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_cvss2 ALTER COLUMN id SET DEFAULT nextval('cve.mitre_metric_cvss2_id_seq'::regclass);


--
-- Name: mitre_metric_cvss30 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_cvss30 ALTER COLUMN id SET DEFAULT nextval('cve.mitre_metric_cvss30_id_seq'::regclass);


--
-- Name: mitre_metric_cvss31 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_cvss31 ALTER COLUMN id SET DEFAULT nextval('cve.mitre_metric_cvss31_id_seq'::regclass);


--
-- Name: mitre_metric_cvss40 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_cvss40 ALTER COLUMN id SET DEFAULT nextval('cve.mitre_metric_cvss40_id_seq'::regclass);


--
-- Name: mitre_metric_kevs id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_kevs ALTER COLUMN id SET DEFAULT nextval('cve.mitre_metric_kevs_id_seq'::regclass);


--
-- Name: mitre_metric_others id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_others ALTER COLUMN id SET DEFAULT nextval('cve.mitre_metric_others_id_seq'::regclass);


--
-- Name: mitre_metric_scenarios id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_scenarios ALTER COLUMN id SET DEFAULT nextval('cve.mitre_metric_scenarios_id_seq'::regclass);


--
-- Name: mitre_metric_ssvcs id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_ssvcs ALTER COLUMN id SET DEFAULT nextval('cve.mitre_metric_ssvcs_id_seq'::regclass);


--
-- Name: mitre_metrics id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metrics ALTER COLUMN id SET DEFAULT nextval('cve.mitre_metrics_id_seq'::regclass);


--
-- Name: mitre_problem_type_description_references id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_problem_type_description_references ALTER COLUMN id SET DEFAULT nextval('cve.mitre_problem_type_description_references_id_seq'::regclass);


--
-- Name: mitre_problem_type_descriptions id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_problem_type_descriptions ALTER COLUMN id SET DEFAULT nextval('cve.mitre_problem_type_descriptions_id_seq'::regclass);


--
-- Name: mitre_problem_types id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_problem_types ALTER COLUMN id SET DEFAULT nextval('cve.mitre_problem_types_id_seq'::regclass);


--
-- Name: mitre_product_cpes id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_cpes ALTER COLUMN id SET DEFAULT nextval('cve.mitre_product_cpes_id_seq'::regclass);


--
-- Name: mitre_product_modules id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_modules ALTER COLUMN id SET DEFAULT nextval('cve.mitre_product_modules_id_seq'::regclass);


--
-- Name: mitre_product_platforms id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_platforms ALTER COLUMN id SET DEFAULT nextval('cve.mitre_product_platforms_id_seq'::regclass);


--
-- Name: mitre_product_program_files id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_program_files ALTER COLUMN id SET DEFAULT nextval('cve.mitre_product_program_files_id_seq'::regclass);


--
-- Name: mitre_product_program_routines id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_program_routines ALTER COLUMN id SET DEFAULT nextval('cve.mitre_product_program_routines_id_seq'::regclass);


--
-- Name: mitre_product_version_changes id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_version_changes ALTER COLUMN id SET DEFAULT nextval('cve.mitre_product_version_changes_id_seq'::regclass);


--
-- Name: mitre_product_versions id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_versions ALTER COLUMN id SET DEFAULT nextval('cve.mitre_product_versions_id_seq'::regclass);


--
-- Name: mitre_products id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_products ALTER COLUMN id SET DEFAULT nextval('cve.mitre_products_id_seq'::regclass);


--
-- Name: mitre_provider_metadata id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_provider_metadata ALTER COLUMN id SET DEFAULT nextval('cve.mitre_provider_metadata_id_seq'::regclass);


--
-- Name: mitre_references id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_references ALTER COLUMN id SET DEFAULT nextval('cve.mitre_references_id_seq'::regclass);


--
-- Name: mitre_solution_supporting_media id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_solution_supporting_media ALTER COLUMN id SET DEFAULT nextval('cve.mitre_solution_supporting_media_id_seq'::regclass);


--
-- Name: mitre_solutions id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_solutions ALTER COLUMN id SET DEFAULT nextval('cve.mitre_solutions_id_seq'::regclass);


--
-- Name: mitre_tags id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_tags ALTER COLUMN id SET DEFAULT nextval('cve.mitre_tags_id_seq'::regclass);


--
-- Name: mitre_taxonomy_mappings id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_taxonomy_mappings ALTER COLUMN id SET DEFAULT nextval('cve.mitre_taxonomy_mappings_id_seq'::regclass);


--
-- Name: mitre_taxonomy_relations id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_taxonomy_relations ALTER COLUMN id SET DEFAULT nextval('cve.mitre_taxonomy_relations_id_seq'::regclass);


--
-- Name: mitre_timelines id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_timelines ALTER COLUMN id SET DEFAULT nextval('cve.mitre_timelines_id_seq'::regclass);


--
-- Name: mitre_workaround_supporting_media id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_workaround_supporting_media ALTER COLUMN id SET DEFAULT nextval('cve.mitre_workaround_supporting_media_id_seq'::regclass);


--
-- Name: mitre_workarounds id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_workarounds ALTER COLUMN id SET DEFAULT nextval('cve.mitre_workarounds_id_seq'::regclass);


--
-- Name: mitres id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitres ALTER COLUMN id SET DEFAULT nextval('cve.mitres_id_seq'::regclass);


--
-- Name: nvd_certs id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_certs ALTER COLUMN id SET DEFAULT nextval('cve.nvd_certs_id_seq'::regclass);


--
-- Name: nvd_cpes id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_cpes ALTER COLUMN id SET DEFAULT nextval('cve.nvd_cpes_id_seq'::regclass);


--
-- Name: nvd_cvss2_extras id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_cvss2_extras ALTER COLUMN id SET DEFAULT nextval('cve.nvd_cvss2_extras_id_seq'::regclass);


--
-- Name: nvd_cvss3 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_cvss3 ALTER COLUMN id SET DEFAULT nextval('cve.nvd_cvss3_id_seq'::regclass);


--
-- Name: nvd_cvss40 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_cvss40 ALTER COLUMN id SET DEFAULT nextval('cve.nvd_cvss40_id_seq'::regclass);


--
-- Name: nvd_cwes id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_cwes ALTER COLUMN id SET DEFAULT nextval('cve.nvd_cwes_id_seq'::regclass);


--
-- Name: nvd_descriptions id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_descriptions ALTER COLUMN id SET DEFAULT nextval('cve.nvd_descriptions_id_seq'::regclass);


--
-- Name: nvd_env_cpes id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_env_cpes ALTER COLUMN id SET DEFAULT nextval('cve.nvd_env_cpes_id_seq'::regclass);


--
-- Name: nvd_references id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_references ALTER COLUMN id SET DEFAULT nextval('cve.nvd_references_id_seq'::regclass);


--
-- Name: nvds id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvds ALTER COLUMN id SET DEFAULT nextval('cve.nvds_id_seq'::regclass);


--
-- Name: paloalto_configurations id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_configurations ALTER COLUMN id SET DEFAULT nextval('cve.paloalto_configurations_id_seq'::regclass);


--
-- Name: paloalto_cvss3 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_cvss3 ALTER COLUMN id SET DEFAULT nextval('cve.paloalto_cvss3_id_seq'::regclass);


--
-- Name: paloalto_cvss40 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_cvss40 ALTER COLUMN id SET DEFAULT nextval('cve.paloalto_cvss40_id_seq'::regclass);


--
-- Name: paloalto_descriptions id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_descriptions ALTER COLUMN id SET DEFAULT nextval('cve.paloalto_descriptions_id_seq'::regclass);


--
-- Name: paloalto_exploits id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_exploits ALTER COLUMN id SET DEFAULT nextval('cve.paloalto_exploits_id_seq'::regclass);


--
-- Name: paloalto_impacts id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_impacts ALTER COLUMN id SET DEFAULT nextval('cve.paloalto_impacts_id_seq'::regclass);


--
-- Name: paloalto_problem_types id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_problem_types ALTER COLUMN id SET DEFAULT nextval('cve.paloalto_problem_types_id_seq'::regclass);


--
-- Name: paloalto_products id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_products ALTER COLUMN id SET DEFAULT nextval('cve.paloalto_products_id_seq'::regclass);


--
-- Name: paloalto_references id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_references ALTER COLUMN id SET DEFAULT nextval('cve.paloalto_references_id_seq'::regclass);


--
-- Name: paloalto_solutions id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_solutions ALTER COLUMN id SET DEFAULT nextval('cve.paloalto_solutions_id_seq'::regclass);


--
-- Name: paloalto_workarounds id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_workarounds ALTER COLUMN id SET DEFAULT nextval('cve.paloalto_workarounds_id_seq'::regclass);


--
-- Name: paloaltos id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloaltos ALTER COLUMN id SET DEFAULT nextval('cve.paloaltos_id_seq'::regclass);


--
-- Name: vulncheck_certs id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_certs ALTER COLUMN id SET DEFAULT nextval('cve.vulncheck_certs_id_seq'::regclass);


--
-- Name: vulncheck_cpes id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_cpes ALTER COLUMN id SET DEFAULT nextval('cve.vulncheck_cpes_id_seq'::regclass);


--
-- Name: vulncheck_cvss2_extras id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_cvss2_extras ALTER COLUMN id SET DEFAULT nextval('cve.vulncheck_cvss2_extras_id_seq'::regclass);


--
-- Name: vulncheck_cvss3 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_cvss3 ALTER COLUMN id SET DEFAULT nextval('cve.vulncheck_cvss3_id_seq'::regclass);


--
-- Name: vulncheck_cvss40 id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_cvss40 ALTER COLUMN id SET DEFAULT nextval('cve.vulncheck_cvss40_id_seq'::regclass);


--
-- Name: vulncheck_cwes id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_cwes ALTER COLUMN id SET DEFAULT nextval('cve.vulncheck_cwes_id_seq'::regclass);


--
-- Name: vulncheck_descriptions id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_descriptions ALTER COLUMN id SET DEFAULT nextval('cve.vulncheck_descriptions_id_seq'::regclass);


--
-- Name: vulncheck_references id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_references ALTER COLUMN id SET DEFAULT nextval('cve.vulncheck_references_id_seq'::regclass);


--
-- Name: vulnchecks id; Type: DEFAULT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulnchecks ALTER COLUMN id SET DEFAULT nextval('cve.vulnchecks_id_seq'::regclass);


--
-- Name: advisories id; Type: DEFAULT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.advisories ALTER COLUMN id SET DEFAULT nextval('oval.advisories_id_seq'::regclass);


--
-- Name: bugzillas id; Type: DEFAULT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.bugzillas ALTER COLUMN id SET DEFAULT nextval('oval.bugzillas_id_seq'::regclass);


--
-- Name: components id; Type: DEFAULT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.components ALTER COLUMN id SET DEFAULT nextval('oval.components_id_seq'::regclass);


--
-- Name: cpes id; Type: DEFAULT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.cpes ALTER COLUMN id SET DEFAULT nextval('oval.cpes_id_seq'::regclass);


--
-- Name: cves id; Type: DEFAULT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.cves ALTER COLUMN id SET DEFAULT nextval('oval.cves_id_seq'::regclass);


--
-- Name: debians id; Type: DEFAULT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.debians ALTER COLUMN id SET DEFAULT nextval('oval.debians_id_seq'::regclass);


--
-- Name: definitions id; Type: DEFAULT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.definitions ALTER COLUMN id SET DEFAULT nextval('oval.definitions_id_seq'::regclass);


--
-- Name: fetch_meta id; Type: DEFAULT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.fetch_meta ALTER COLUMN id SET DEFAULT nextval('oval.fetch_meta_id_seq'::regclass);


--
-- Name: packages id; Type: DEFAULT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.packages ALTER COLUMN id SET DEFAULT nextval('oval.packages_id_seq'::regclass);


--
-- Name: references id; Type: DEFAULT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval."references" ALTER COLUMN id SET DEFAULT nextval('oval.references_id_seq'::regclass);


--
-- Name: resolutions id; Type: DEFAULT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.resolutions ALTER COLUMN id SET DEFAULT nextval('oval.resolutions_id_seq'::regclass);


--
-- Name: roots id; Type: DEFAULT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.roots ALTER COLUMN id SET DEFAULT nextval('oval.roots_id_seq'::regclass);


--
-- Name: categorized_cpes categorized_cpes_pkey; Type: CONSTRAINT; Schema: cpe; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cpe.categorized_cpes
    ADD CONSTRAINT categorized_cpes_pkey PRIMARY KEY (id);


--
-- Name: fetch_meta fetch_meta_pkey; Type: CONSTRAINT; Schema: cpe; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cpe.fetch_meta
    ADD CONSTRAINT fetch_meta_pkey PRIMARY KEY (id);


--
-- Name: cisco_bug_ids cisco_bug_ids_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.cisco_bug_ids
    ADD CONSTRAINT cisco_bug_ids_pkey PRIMARY KEY (id);


--
-- Name: cisco_cwe_ids cisco_cwe_ids_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.cisco_cwe_ids
    ADD CONSTRAINT cisco_cwe_ids_pkey PRIMARY KEY (id);


--
-- Name: cisco_products cisco_products_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.cisco_products
    ADD CONSTRAINT cisco_products_pkey PRIMARY KEY (id);


--
-- Name: cisco_references cisco_references_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.cisco_references
    ADD CONSTRAINT cisco_references_pkey PRIMARY KEY (id);


--
-- Name: ciscos ciscos_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.ciscos
    ADD CONSTRAINT ciscos_pkey PRIMARY KEY (id);


--
-- Name: euvd_aliases euvd_aliases_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.euvd_aliases
    ADD CONSTRAINT euvd_aliases_pkey PRIMARY KEY (id);


--
-- Name: euvd_references euvd_references_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.euvd_references
    ADD CONSTRAINT euvd_references_pkey PRIMARY KEY (id);


--
-- Name: euvds euvds_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.euvds
    ADD CONSTRAINT euvds_pkey PRIMARY KEY (id);


--
-- Name: fetch_meta fetch_meta_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.fetch_meta
    ADD CONSTRAINT fetch_meta_pkey PRIMARY KEY (id);


--
-- Name: fortinet_cpes fortinet_cpes_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.fortinet_cpes
    ADD CONSTRAINT fortinet_cpes_pkey PRIMARY KEY (id);


--
-- Name: fortinet_cvss3 fortinet_cvss3_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.fortinet_cvss3
    ADD CONSTRAINT fortinet_cvss3_pkey PRIMARY KEY (id);


--
-- Name: fortinet_cwes fortinet_cwes_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.fortinet_cwes
    ADD CONSTRAINT fortinet_cwes_pkey PRIMARY KEY (id);


--
-- Name: fortinet_references fortinet_references_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.fortinet_references
    ADD CONSTRAINT fortinet_references_pkey PRIMARY KEY (id);


--
-- Name: fortinets fortinets_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.fortinets
    ADD CONSTRAINT fortinets_pkey PRIMARY KEY (id);


--
-- Name: jvn_certs jvn_certs_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.jvn_certs
    ADD CONSTRAINT jvn_certs_pkey PRIMARY KEY (id);


--
-- Name: jvn_cpes jvn_cpes_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.jvn_cpes
    ADD CONSTRAINT jvn_cpes_pkey PRIMARY KEY (id);


--
-- Name: jvn_cvss2 jvn_cvss2_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.jvn_cvss2
    ADD CONSTRAINT jvn_cvss2_pkey PRIMARY KEY (id);


--
-- Name: jvn_cvss3 jvn_cvss3_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.jvn_cvss3
    ADD CONSTRAINT jvn_cvss3_pkey PRIMARY KEY (id);


--
-- Name: jvn_references jvn_references_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.jvn_references
    ADD CONSTRAINT jvn_references_pkey PRIMARY KEY (id);


--
-- Name: jvns jvns_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.jvns
    ADD CONSTRAINT jvns_pkey PRIMARY KEY (id);


--
-- Name: mitre_configuration_supporting_media mitre_configuration_supporting_media_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_configuration_supporting_media
    ADD CONSTRAINT mitre_configuration_supporting_media_pkey PRIMARY KEY (id);


--
-- Name: mitre_configurations mitre_configurations_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_configurations
    ADD CONSTRAINT mitre_configurations_pkey PRIMARY KEY (id);


--
-- Name: mitre_containers mitre_containers_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_containers
    ADD CONSTRAINT mitre_containers_pkey PRIMARY KEY (id);


--
-- Name: mitre_credits mitre_credits_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_credits
    ADD CONSTRAINT mitre_credits_pkey PRIMARY KEY (id);


--
-- Name: mitre_cve_metadata mitre_cve_metadata_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_cve_metadata
    ADD CONSTRAINT mitre_cve_metadata_pkey PRIMARY KEY (id);


--
-- Name: mitre_description_supporting_media mitre_description_supporting_media_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_description_supporting_media
    ADD CONSTRAINT mitre_description_supporting_media_pkey PRIMARY KEY (id);


--
-- Name: mitre_descriptions mitre_descriptions_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_descriptions
    ADD CONSTRAINT mitre_descriptions_pkey PRIMARY KEY (id);


--
-- Name: mitre_exploit_supporting_media mitre_exploit_supporting_media_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_exploit_supporting_media
    ADD CONSTRAINT mitre_exploit_supporting_media_pkey PRIMARY KEY (id);


--
-- Name: mitre_exploits mitre_exploits_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_exploits
    ADD CONSTRAINT mitre_exploits_pkey PRIMARY KEY (id);


--
-- Name: mitre_impact_description_supporting_media mitre_impact_description_supporting_media_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_impact_description_supporting_media
    ADD CONSTRAINT mitre_impact_description_supporting_media_pkey PRIMARY KEY (id);


--
-- Name: mitre_impact_descriptions mitre_impact_descriptions_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_impact_descriptions
    ADD CONSTRAINT mitre_impact_descriptions_pkey PRIMARY KEY (id);


--
-- Name: mitre_impacts mitre_impacts_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_impacts
    ADD CONSTRAINT mitre_impacts_pkey PRIMARY KEY (id);


--
-- Name: mitre_metric_cvss2 mitre_metric_cvss2_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_cvss2
    ADD CONSTRAINT mitre_metric_cvss2_pkey PRIMARY KEY (id);


--
-- Name: mitre_metric_cvss30 mitre_metric_cvss30_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_cvss30
    ADD CONSTRAINT mitre_metric_cvss30_pkey PRIMARY KEY (id);


--
-- Name: mitre_metric_cvss31 mitre_metric_cvss31_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_cvss31
    ADD CONSTRAINT mitre_metric_cvss31_pkey PRIMARY KEY (id);


--
-- Name: mitre_metric_cvss40 mitre_metric_cvss40_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_cvss40
    ADD CONSTRAINT mitre_metric_cvss40_pkey PRIMARY KEY (id);


--
-- Name: mitre_metric_kevs mitre_metric_kevs_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_kevs
    ADD CONSTRAINT mitre_metric_kevs_pkey PRIMARY KEY (id);


--
-- Name: mitre_metric_others mitre_metric_others_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_others
    ADD CONSTRAINT mitre_metric_others_pkey PRIMARY KEY (id);


--
-- Name: mitre_metric_scenarios mitre_metric_scenarios_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_scenarios
    ADD CONSTRAINT mitre_metric_scenarios_pkey PRIMARY KEY (id);


--
-- Name: mitre_metric_ssvcs mitre_metric_ssvcs_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metric_ssvcs
    ADD CONSTRAINT mitre_metric_ssvcs_pkey PRIMARY KEY (id);


--
-- Name: mitre_metrics mitre_metrics_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_metrics
    ADD CONSTRAINT mitre_metrics_pkey PRIMARY KEY (id);


--
-- Name: mitre_problem_type_description_references mitre_problem_type_description_references_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_problem_type_description_references
    ADD CONSTRAINT mitre_problem_type_description_references_pkey PRIMARY KEY (id);


--
-- Name: mitre_problem_type_descriptions mitre_problem_type_descriptions_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_problem_type_descriptions
    ADD CONSTRAINT mitre_problem_type_descriptions_pkey PRIMARY KEY (id);


--
-- Name: mitre_problem_types mitre_problem_types_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_problem_types
    ADD CONSTRAINT mitre_problem_types_pkey PRIMARY KEY (id);


--
-- Name: mitre_product_cpes mitre_product_cpes_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_cpes
    ADD CONSTRAINT mitre_product_cpes_pkey PRIMARY KEY (id);


--
-- Name: mitre_product_modules mitre_product_modules_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_modules
    ADD CONSTRAINT mitre_product_modules_pkey PRIMARY KEY (id);


--
-- Name: mitre_product_platforms mitre_product_platforms_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_platforms
    ADD CONSTRAINT mitre_product_platforms_pkey PRIMARY KEY (id);


--
-- Name: mitre_product_program_files mitre_product_program_files_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_program_files
    ADD CONSTRAINT mitre_product_program_files_pkey PRIMARY KEY (id);


--
-- Name: mitre_product_program_routines mitre_product_program_routines_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_program_routines
    ADD CONSTRAINT mitre_product_program_routines_pkey PRIMARY KEY (id);


--
-- Name: mitre_product_version_changes mitre_product_version_changes_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_version_changes
    ADD CONSTRAINT mitre_product_version_changes_pkey PRIMARY KEY (id);


--
-- Name: mitre_product_versions mitre_product_versions_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_product_versions
    ADD CONSTRAINT mitre_product_versions_pkey PRIMARY KEY (id);


--
-- Name: mitre_products mitre_products_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_products
    ADD CONSTRAINT mitre_products_pkey PRIMARY KEY (id);


--
-- Name: mitre_provider_metadata mitre_provider_metadata_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_provider_metadata
    ADD CONSTRAINT mitre_provider_metadata_pkey PRIMARY KEY (id);


--
-- Name: mitre_references mitre_references_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_references
    ADD CONSTRAINT mitre_references_pkey PRIMARY KEY (id);


--
-- Name: mitre_solution_supporting_media mitre_solution_supporting_media_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_solution_supporting_media
    ADD CONSTRAINT mitre_solution_supporting_media_pkey PRIMARY KEY (id);


--
-- Name: mitre_solutions mitre_solutions_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_solutions
    ADD CONSTRAINT mitre_solutions_pkey PRIMARY KEY (id);


--
-- Name: mitre_tags mitre_tags_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_tags
    ADD CONSTRAINT mitre_tags_pkey PRIMARY KEY (id);


--
-- Name: mitre_taxonomy_mappings mitre_taxonomy_mappings_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_taxonomy_mappings
    ADD CONSTRAINT mitre_taxonomy_mappings_pkey PRIMARY KEY (id);


--
-- Name: mitre_taxonomy_relations mitre_taxonomy_relations_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_taxonomy_relations
    ADD CONSTRAINT mitre_taxonomy_relations_pkey PRIMARY KEY (id);


--
-- Name: mitre_timelines mitre_timelines_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_timelines
    ADD CONSTRAINT mitre_timelines_pkey PRIMARY KEY (id);


--
-- Name: mitre_workaround_supporting_media mitre_workaround_supporting_media_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_workaround_supporting_media
    ADD CONSTRAINT mitre_workaround_supporting_media_pkey PRIMARY KEY (id);


--
-- Name: mitre_workarounds mitre_workarounds_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitre_workarounds
    ADD CONSTRAINT mitre_workarounds_pkey PRIMARY KEY (id);


--
-- Name: mitres mitres_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.mitres
    ADD CONSTRAINT mitres_pkey PRIMARY KEY (id);


--
-- Name: nvd_certs nvd_certs_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_certs
    ADD CONSTRAINT nvd_certs_pkey PRIMARY KEY (id);


--
-- Name: nvd_cpes nvd_cpes_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_cpes
    ADD CONSTRAINT nvd_cpes_pkey PRIMARY KEY (id);


--
-- Name: nvd_cvss2_extras nvd_cvss2_extras_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_cvss2_extras
    ADD CONSTRAINT nvd_cvss2_extras_pkey PRIMARY KEY (id);


--
-- Name: nvd_cvss3 nvd_cvss3_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_cvss3
    ADD CONSTRAINT nvd_cvss3_pkey PRIMARY KEY (id);


--
-- Name: nvd_cvss40 nvd_cvss40_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_cvss40
    ADD CONSTRAINT nvd_cvss40_pkey PRIMARY KEY (id);


--
-- Name: nvd_cwes nvd_cwes_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_cwes
    ADD CONSTRAINT nvd_cwes_pkey PRIMARY KEY (id);


--
-- Name: nvd_descriptions nvd_descriptions_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_descriptions
    ADD CONSTRAINT nvd_descriptions_pkey PRIMARY KEY (id);


--
-- Name: nvd_env_cpes nvd_env_cpes_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_env_cpes
    ADD CONSTRAINT nvd_env_cpes_pkey PRIMARY KEY (id);


--
-- Name: nvd_references nvd_references_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvd_references
    ADD CONSTRAINT nvd_references_pkey PRIMARY KEY (id);


--
-- Name: nvds nvds_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.nvds
    ADD CONSTRAINT nvds_pkey PRIMARY KEY (id);


--
-- Name: paloalto_configurations paloalto_configurations_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_configurations
    ADD CONSTRAINT paloalto_configurations_pkey PRIMARY KEY (id);


--
-- Name: paloalto_cvss3 paloalto_cvss3_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_cvss3
    ADD CONSTRAINT paloalto_cvss3_pkey PRIMARY KEY (id);


--
-- Name: paloalto_cvss40 paloalto_cvss40_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_cvss40
    ADD CONSTRAINT paloalto_cvss40_pkey PRIMARY KEY (id);


--
-- Name: paloalto_descriptions paloalto_descriptions_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_descriptions
    ADD CONSTRAINT paloalto_descriptions_pkey PRIMARY KEY (id);


--
-- Name: paloalto_exploits paloalto_exploits_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_exploits
    ADD CONSTRAINT paloalto_exploits_pkey PRIMARY KEY (id);


--
-- Name: paloalto_impacts paloalto_impacts_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_impacts
    ADD CONSTRAINT paloalto_impacts_pkey PRIMARY KEY (id);


--
-- Name: paloalto_problem_types paloalto_problem_types_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_problem_types
    ADD CONSTRAINT paloalto_problem_types_pkey PRIMARY KEY (id);


--
-- Name: paloalto_products paloalto_products_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_products
    ADD CONSTRAINT paloalto_products_pkey PRIMARY KEY (id);


--
-- Name: paloalto_references paloalto_references_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_references
    ADD CONSTRAINT paloalto_references_pkey PRIMARY KEY (id);


--
-- Name: paloalto_solutions paloalto_solutions_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_solutions
    ADD CONSTRAINT paloalto_solutions_pkey PRIMARY KEY (id);


--
-- Name: paloalto_workarounds paloalto_workarounds_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloalto_workarounds
    ADD CONSTRAINT paloalto_workarounds_pkey PRIMARY KEY (id);


--
-- Name: paloaltos paloaltos_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.paloaltos
    ADD CONSTRAINT paloaltos_pkey PRIMARY KEY (id);


--
-- Name: vulncheck_certs vulncheck_certs_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_certs
    ADD CONSTRAINT vulncheck_certs_pkey PRIMARY KEY (id);


--
-- Name: vulncheck_cpes vulncheck_cpes_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_cpes
    ADD CONSTRAINT vulncheck_cpes_pkey PRIMARY KEY (id);


--
-- Name: vulncheck_cvss2_extras vulncheck_cvss2_extras_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_cvss2_extras
    ADD CONSTRAINT vulncheck_cvss2_extras_pkey PRIMARY KEY (id);


--
-- Name: vulncheck_cvss3 vulncheck_cvss3_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_cvss3
    ADD CONSTRAINT vulncheck_cvss3_pkey PRIMARY KEY (id);


--
-- Name: vulncheck_cvss40 vulncheck_cvss40_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_cvss40
    ADD CONSTRAINT vulncheck_cvss40_pkey PRIMARY KEY (id);


--
-- Name: vulncheck_cwes vulncheck_cwes_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_cwes
    ADD CONSTRAINT vulncheck_cwes_pkey PRIMARY KEY (id);


--
-- Name: vulncheck_descriptions vulncheck_descriptions_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_descriptions
    ADD CONSTRAINT vulncheck_descriptions_pkey PRIMARY KEY (id);


--
-- Name: vulncheck_references vulncheck_references_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulncheck_references
    ADD CONSTRAINT vulncheck_references_pkey PRIMARY KEY (id);


--
-- Name: vulnchecks vulnchecks_pkey; Type: CONSTRAINT; Schema: cve; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY cve.vulnchecks
    ADD CONSTRAINT vulnchecks_pkey PRIMARY KEY (id);


--
-- Name: source_status source_status_pkey; Type: CONSTRAINT; Schema: meta; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY meta.source_status
    ADD CONSTRAINT source_status_pkey PRIMARY KEY (source, feed, release);


--
-- Name: kb_supersedence kb_supersedence_pkey; Type: CONSTRAINT; Schema: msrc; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY msrc.kb_supersedence
    ADD CONSTRAINT kb_supersedence_pkey PRIMARY KEY (kb_id);


--
-- Name: load_meta load_meta_pkey; Type: CONSTRAINT; Schema: msrc; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY msrc.load_meta
    ADD CONSTRAINT load_meta_pkey PRIMARY KEY (singleton);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: msrc; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY msrc.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: vulnerabilities vulnerabilities_pkey; Type: CONSTRAINT; Schema: msrc; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY msrc.vulnerabilities
    ADD CONSTRAINT vulnerabilities_pkey PRIMARY KEY (cve_id);


--
-- Name: advisories advisories_pkey; Type: CONSTRAINT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.advisories
    ADD CONSTRAINT advisories_pkey PRIMARY KEY (id);


--
-- Name: bugzillas bugzillas_pkey; Type: CONSTRAINT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.bugzillas
    ADD CONSTRAINT bugzillas_pkey PRIMARY KEY (id);


--
-- Name: components components_pkey; Type: CONSTRAINT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.components
    ADD CONSTRAINT components_pkey PRIMARY KEY (id);


--
-- Name: cpes cpes_pkey; Type: CONSTRAINT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.cpes
    ADD CONSTRAINT cpes_pkey PRIMARY KEY (id);


--
-- Name: cves cves_pkey; Type: CONSTRAINT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.cves
    ADD CONSTRAINT cves_pkey PRIMARY KEY (id);


--
-- Name: debians debians_pkey; Type: CONSTRAINT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.debians
    ADD CONSTRAINT debians_pkey PRIMARY KEY (id);


--
-- Name: definitions definitions_pkey; Type: CONSTRAINT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.definitions
    ADD CONSTRAINT definitions_pkey PRIMARY KEY (id);


--
-- Name: fetch_meta fetch_meta_pkey; Type: CONSTRAINT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.fetch_meta
    ADD CONSTRAINT fetch_meta_pkey PRIMARY KEY (id);


--
-- Name: packages packages_pkey; Type: CONSTRAINT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.packages
    ADD CONSTRAINT packages_pkey PRIMARY KEY (id);


--
-- Name: references references_pkey; Type: CONSTRAINT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval."references"
    ADD CONSTRAINT references_pkey PRIMARY KEY (id);


--
-- Name: resolutions resolutions_pkey; Type: CONSTRAINT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.resolutions
    ADD CONSTRAINT resolutions_pkey PRIMARY KEY (id);


--
-- Name: roots roots_pkey; Type: CONSTRAINT; Schema: oval; Owner: vulnfeed_ingest
--

ALTER TABLE ONLY oval.roots
    ADD CONSTRAINT roots_pkey PRIMARY KEY (id);


--
-- Name: idx_categorized_cpe_cpe_uri; Type: INDEX; Schema: cpe; Owner: vulnfeed_ingest
--

CREATE INDEX idx_categorized_cpe_cpe_uri ON cpe.categorized_cpes USING btree (cpe_uri);


--
-- Name: idx_categorized_cpe_product; Type: INDEX; Schema: cpe; Owner: vulnfeed_ingest
--

CREATE INDEX idx_categorized_cpe_product ON cpe.categorized_cpes USING btree (product);


--
-- Name: idx_categorized_cpe_title; Type: INDEX; Schema: cpe; Owner: vulnfeed_ingest
--

CREATE INDEX idx_categorized_cpe_title ON cpe.categorized_cpes USING btree (title);


--
-- Name: idx_categorized_cpe_vendor; Type: INDEX; Schema: cpe; Owner: vulnfeed_ingest
--

CREATE INDEX idx_categorized_cpe_vendor ON cpe.categorized_cpes USING btree (vendor);


--
-- Name: idx_fetch_meta_deleted_at; Type: INDEX; Schema: cpe; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fetch_meta_deleted_at ON cpe.fetch_meta USING btree (deleted_at);


--
-- Name: idx_cisco_bug_ids_cisco_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cisco_bug_ids_cisco_id ON cve.cisco_bug_ids USING btree (cisco_id);


--
-- Name: idx_cisco_bugid; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cisco_bugid ON cve.cisco_bug_ids USING btree (bug_id);


--
-- Name: idx_cisco_cwe_ids_cisco_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cisco_cwe_ids_cisco_id ON cve.cisco_cwe_ids USING btree (cisco_id);


--
-- Name: idx_cisco_cweid; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cisco_cweid ON cve.cisco_cwe_ids USING btree (cwe_id);


--
-- Name: idx_cisco_products_cisco_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cisco_products_cisco_id ON cve.cisco_products USING btree (cisco_id);


--
-- Name: idx_cisco_products_formatted_string; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cisco_products_formatted_string ON cve.cisco_products USING btree (formatted_string);


--
-- Name: idx_cisco_products_part; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cisco_products_part ON cve.cisco_products USING btree (part);


--
-- Name: idx_cisco_products_product; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cisco_products_product ON cve.cisco_products USING btree (product);


--
-- Name: idx_cisco_products_uri; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cisco_products_uri ON cve.cisco_products USING btree (uri);


--
-- Name: idx_cisco_products_vendor; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cisco_products_vendor ON cve.cisco_products USING btree (vendor);


--
-- Name: idx_cisco_references_cisco_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cisco_references_cisco_id ON cve.cisco_references USING btree (cisco_id);


--
-- Name: idx_ciscos_cveid; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_ciscos_cveid ON cve.ciscos USING btree (cve_id);


--
-- Name: idx_euvd_aliases_euvd_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_euvd_aliases_euvd_id ON cve.euvd_aliases USING btree (euvd_id);


--
-- Name: idx_euvd_references_euvd_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_euvd_references_euvd_id ON cve.euvd_references USING btree (euvd_id);


--
-- Name: idx_euvds_euvdid; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_euvds_euvdid ON cve.euvds USING btree (euvd_id);


--
-- Name: idx_fetch_meta_deleted_at; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fetch_meta_deleted_at ON cve.fetch_meta USING btree (deleted_at);


--
-- Name: idx_fortinet_cpes_formatted_string; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fortinet_cpes_formatted_string ON cve.fortinet_cpes USING btree (formatted_string);


--
-- Name: idx_fortinet_cpes_fortinet_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fortinet_cpes_fortinet_id ON cve.fortinet_cpes USING btree (fortinet_id);


--
-- Name: idx_fortinet_cpes_part; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fortinet_cpes_part ON cve.fortinet_cpes USING btree (part);


--
-- Name: idx_fortinet_cpes_product; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fortinet_cpes_product ON cve.fortinet_cpes USING btree (product);


--
-- Name: idx_fortinet_cpes_uri; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fortinet_cpes_uri ON cve.fortinet_cpes USING btree (uri);


--
-- Name: idx_fortinet_cpes_vendor; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fortinet_cpes_vendor ON cve.fortinet_cpes USING btree (vendor);


--
-- Name: idx_fortinet_cvss3_fortinet_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fortinet_cvss3_fortinet_id ON cve.fortinet_cvss3 USING btree (fortinet_id);


--
-- Name: idx_fortinet_cwes_fortinet_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fortinet_cwes_fortinet_id ON cve.fortinet_cwes USING btree (fortinet_id);


--
-- Name: idx_fortinet_references_fortinet_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fortinet_references_fortinet_id ON cve.fortinet_references USING btree (fortinet_id);


--
-- Name: idx_fortinets_cveid; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fortinets_cveid ON cve.fortinets USING btree (cve_id);


--
-- Name: idx_jvn_certs_jvn_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_jvn_certs_jvn_id ON cve.jvn_certs USING btree (jvn_id);


--
-- Name: idx_jvn_cpes_formatted_string; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_jvn_cpes_formatted_string ON cve.jvn_cpes USING btree (formatted_string);


--
-- Name: idx_jvn_cpes_jvn_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_jvn_cpes_jvn_id ON cve.jvn_cpes USING btree (jvn_id);


--
-- Name: idx_jvn_cpes_part; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_jvn_cpes_part ON cve.jvn_cpes USING btree (part);


--
-- Name: idx_jvn_cpes_product; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_jvn_cpes_product ON cve.jvn_cpes USING btree (product);


--
-- Name: idx_jvn_cpes_uri; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_jvn_cpes_uri ON cve.jvn_cpes USING btree (uri);


--
-- Name: idx_jvn_cpes_vendor; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_jvn_cpes_vendor ON cve.jvn_cpes USING btree (vendor);


--
-- Name: idx_jvn_cvss2_jvn_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_jvn_cvss2_jvn_id ON cve.jvn_cvss2 USING btree (jvn_id);


--
-- Name: idx_jvn_cvss3_jvn_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_jvn_cvss3_jvn_id ON cve.jvn_cvss3 USING btree (jvn_id);


--
-- Name: idx_jvn_references_jvn_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_jvn_references_jvn_id ON cve.jvn_references USING btree (jvn_id);


--
-- Name: idx_jvns_cveid; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_jvns_cveid ON cve.jvns USING btree (cve_id);


--
-- Name: idx_mitre_configuration; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_configuration ON cve.mitre_configurations USING btree (mitre_container_id);


--
-- Name: idx_mitre_configuration_supporting_media; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_configuration_supporting_media ON cve.mitre_configuration_supporting_media USING btree (mitre_configuration_id);


--
-- Name: idx_mitre_containers; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_containers ON cve.mitre_containers USING btree (mitre_id);


--
-- Name: idx_mitre_credit; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_credit ON cve.mitre_credits USING btree (mitre_container_id);


--
-- Name: idx_mitre_cve_metadata; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_cve_metadata ON cve.mitre_cve_metadata USING btree (mitre_id);


--
-- Name: idx_mitre_cve_metadata_cveid; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_cve_metadata_cveid ON cve.mitre_cve_metadata USING btree (cve_id);


--
-- Name: idx_mitre_description; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_description ON cve.mitre_descriptions USING btree (mitre_container_id);


--
-- Name: idx_mitre_description_supporting_media; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_description_supporting_media ON cve.mitre_description_supporting_media USING btree (mitre_description_id);


--
-- Name: idx_mitre_exploit; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_exploit ON cve.mitre_exploits USING btree (mitre_container_id);


--
-- Name: idx_mitre_exploit_supporting_media; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_exploit_supporting_media ON cve.mitre_exploit_supporting_media USING btree (mitre_exploit_id);


--
-- Name: idx_mitre_impact; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_impact ON cve.mitre_impacts USING btree (mitre_container_id);


--
-- Name: idx_mitre_impact_description; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_impact_description ON cve.mitre_impact_descriptions USING btree (mitre_impact_id);


--
-- Name: idx_mitre_impact_description_supporting_media; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_impact_description_supporting_media ON cve.mitre_impact_description_supporting_media USING btree (mitre_impact_description_id);


--
-- Name: idx_mitre_metric; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_metric ON cve.mitre_metrics USING btree (mitre_container_id);


--
-- Name: idx_mitre_metric_cvss2; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_metric_cvss2 ON cve.mitre_metric_cvss2 USING btree (mitre_metric_id);


--
-- Name: idx_mitre_metric_cvss30; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_metric_cvss30 ON cve.mitre_metric_cvss30 USING btree (mitre_metric_id);


--
-- Name: idx_mitre_metric_cvss31; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_metric_cvss31 ON cve.mitre_metric_cvss31 USING btree (mitre_metric_id);


--
-- Name: idx_mitre_metric_cvss40; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_metric_cvss40 ON cve.mitre_metric_cvss40 USING btree (mitre_metric_id);


--
-- Name: idx_mitre_metric_kev; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_metric_kev ON cve.mitre_metric_kevs USING btree (mitre_metric_id);


--
-- Name: idx_mitre_metric_other; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_metric_other ON cve.mitre_metric_others USING btree (mitre_metric_id);


--
-- Name: idx_mitre_metric_scenario; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_metric_scenario ON cve.mitre_metric_scenarios USING btree (mitre_metric_id);


--
-- Name: idx_mitre_metric_ssvc; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_metric_ssvc ON cve.mitre_metric_ssvcs USING btree (mitre_metric_id);


--
-- Name: idx_mitre_problem_type; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_problem_type ON cve.mitre_problem_types USING btree (mitre_container_id);


--
-- Name: idx_mitre_problem_type_description; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_problem_type_description ON cve.mitre_problem_type_descriptions USING btree (mitre_problem_type_id);


--
-- Name: idx_mitre_problem_type_description_reference; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_problem_type_description_reference ON cve.mitre_problem_type_description_references USING btree (mitre_problem_type_description_id);


--
-- Name: idx_mitre_product; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_product ON cve.mitre_products USING btree (mitre_container_id);


--
-- Name: idx_mitre_product_cpe; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_product_cpe ON cve.mitre_product_cpes USING btree (mitre_product_id);


--
-- Name: idx_mitre_product_module; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_product_module ON cve.mitre_product_modules USING btree (mitre_product_id);


--
-- Name: idx_mitre_product_platform; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_product_platform ON cve.mitre_product_platforms USING btree (mitre_product_id);


--
-- Name: idx_mitre_product_program_file; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_product_program_file ON cve.mitre_product_program_files USING btree (mitre_product_id);


--
-- Name: idx_mitre_product_program_routine; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_product_program_routine ON cve.mitre_product_program_routines USING btree (mitre_product_id);


--
-- Name: idx_mitre_product_version; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_product_version ON cve.mitre_product_versions USING btree (mitre_product_id);


--
-- Name: idx_mitre_product_version_change; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_product_version_change ON cve.mitre_product_version_changes USING btree (mitre_product_version_id);


--
-- Name: idx_mitre_provider_metadata; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_provider_metadata ON cve.mitre_provider_metadata USING btree (mitre_container_id);


--
-- Name: idx_mitre_reference; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_reference ON cve.mitre_references USING btree (mitre_container_id);


--
-- Name: idx_mitre_solution; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_solution ON cve.mitre_solutions USING btree (mitre_container_id);


--
-- Name: idx_mitre_solution_supporting_media; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_solution_supporting_media ON cve.mitre_solution_supporting_media USING btree (mitre_solution_id);


--
-- Name: idx_mitre_tag; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_tag ON cve.mitre_tags USING btree (mitre_container_id);


--
-- Name: idx_mitre_taxonomy_mapping; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_taxonomy_mapping ON cve.mitre_taxonomy_mappings USING btree (mitre_container_id);


--
-- Name: idx_mitre_taxonomy_relation; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_taxonomy_relation ON cve.mitre_taxonomy_relations USING btree (mitre_taxonomy_mapping_id);


--
-- Name: idx_mitre_timeline; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_timeline ON cve.mitre_timelines USING btree (mitre_container_id);


--
-- Name: idx_mitre_workaround; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_workaround ON cve.mitre_workarounds USING btree (mitre_container_id);


--
-- Name: idx_mitre_workaround_supporting_media; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_mitre_workaround_supporting_media ON cve.mitre_workaround_supporting_media USING btree (mitre_workaround_id);


--
-- Name: idx_nvd_certs_nvd_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_certs_nvd_id ON cve.nvd_certs USING btree (nvd_id);


--
-- Name: idx_nvd_cpes_formatted_string; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_cpes_formatted_string ON cve.nvd_cpes USING btree (formatted_string);


--
-- Name: idx_nvd_cpes_nvd_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_cpes_nvd_id ON cve.nvd_cpes USING btree (nvd_id);


--
-- Name: idx_nvd_cpes_part; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_cpes_part ON cve.nvd_cpes USING btree (part);


--
-- Name: idx_nvd_cpes_product; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_cpes_product ON cve.nvd_cpes USING btree (product);


--
-- Name: idx_nvd_cpes_uri; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_cpes_uri ON cve.nvd_cpes USING btree (uri);


--
-- Name: idx_nvd_cpes_vendor; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_cpes_vendor ON cve.nvd_cpes USING btree (vendor);


--
-- Name: idx_nvd_cvss2_extra_nvd_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_cvss2_extra_nvd_id ON cve.nvd_cvss2_extras USING btree (nvd_id);


--
-- Name: idx_nvd_cvss3_nvd_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_cvss3_nvd_id ON cve.nvd_cvss3 USING btree (nvd_id);


--
-- Name: idx_nvd_cvss40_nvd_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_cvss40_nvd_id ON cve.nvd_cvss40 USING btree (nvd_id);


--
-- Name: idx_nvd_cwes_nvd_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_cwes_nvd_id ON cve.nvd_cwes USING btree (nvd_id);


--
-- Name: idx_nvd_descriptions_nvd_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_descriptions_nvd_id ON cve.nvd_descriptions USING btree (nvd_id);


--
-- Name: idx_nvd_env_cpes_formatted_string; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_env_cpes_formatted_string ON cve.nvd_env_cpes USING btree (formatted_string);


--
-- Name: idx_nvd_env_cpes_nvd_cpe_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_env_cpes_nvd_cpe_id ON cve.nvd_env_cpes USING btree (nvd_cpe_id);


--
-- Name: idx_nvd_env_cpes_part; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_env_cpes_part ON cve.nvd_env_cpes USING btree (part);


--
-- Name: idx_nvd_env_cpes_product; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_env_cpes_product ON cve.nvd_env_cpes USING btree (product);


--
-- Name: idx_nvd_env_cpes_uri; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_env_cpes_uri ON cve.nvd_env_cpes USING btree (uri);


--
-- Name: idx_nvd_env_cpes_vendor; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_env_cpes_vendor ON cve.nvd_env_cpes USING btree (vendor);


--
-- Name: idx_nvd_references_nvd_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvd_references_nvd_id ON cve.nvd_references USING btree (nvd_id);


--
-- Name: idx_nvds_cveid; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_nvds_cveid ON cve.nvds USING btree (cve_id);


--
-- Name: idx_paloalto_affected_paloalto_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_affected_paloalto_id ON cve.paloalto_products USING btree (paloalto_id);


--
-- Name: idx_paloalto_configurations_paloalto_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_configurations_paloalto_id ON cve.paloalto_configurations USING btree (paloalto_id);


--
-- Name: idx_paloalto_cvss3_paloalto_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_cvss3_paloalto_id ON cve.paloalto_cvss3 USING btree (paloalto_id);


--
-- Name: idx_paloalto_cvss40_paloalto_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_cvss40_paloalto_id ON cve.paloalto_cvss40 USING btree (paloalto_id);


--
-- Name: idx_paloalto_descriptions_paloalto_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_descriptions_paloalto_id ON cve.paloalto_descriptions USING btree (paloalto_id);


--
-- Name: idx_paloalto_exploits_paloalto_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_exploits_paloalto_id ON cve.paloalto_exploits USING btree (paloalto_id);


--
-- Name: idx_paloalto_impacts_paloalto_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_impacts_paloalto_id ON cve.paloalto_impacts USING btree (paloalto_id);


--
-- Name: idx_paloalto_problem_types_paloalto_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_problem_types_paloalto_id ON cve.paloalto_problem_types USING btree (paloalto_id);


--
-- Name: idx_paloalto_products_formatted_string; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_products_formatted_string ON cve.paloalto_products USING btree (formatted_string);


--
-- Name: idx_paloalto_products_part; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_products_part ON cve.paloalto_products USING btree (part);


--
-- Name: idx_paloalto_products_product; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_products_product ON cve.paloalto_products USING btree (product);


--
-- Name: idx_paloalto_products_uri; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_products_uri ON cve.paloalto_products USING btree (uri);


--
-- Name: idx_paloalto_products_vendor; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_products_vendor ON cve.paloalto_products USING btree (vendor);


--
-- Name: idx_paloalto_references_paloalto_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_references_paloalto_id ON cve.paloalto_references USING btree (paloalto_id);


--
-- Name: idx_paloalto_solutions_paloalto_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_solutions_paloalto_id ON cve.paloalto_solutions USING btree (paloalto_id);


--
-- Name: idx_paloalto_workarounds_paloalto_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloalto_workarounds_paloalto_id ON cve.paloalto_workarounds USING btree (paloalto_id);


--
-- Name: idx_paloaltos_cveid; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_paloaltos_cveid ON cve.paloaltos USING btree (cve_id);


--
-- Name: idx_vulncheck_certs_vulncheck_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_certs_vulncheck_id ON cve.vulncheck_certs USING btree (vulncheck_id);


--
-- Name: idx_vulncheck_cpes_formatted_string; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_cpes_formatted_string ON cve.vulncheck_cpes USING btree (formatted_string);


--
-- Name: idx_vulncheck_cpes_part; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_cpes_part ON cve.vulncheck_cpes USING btree (part);


--
-- Name: idx_vulncheck_cpes_product; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_cpes_product ON cve.vulncheck_cpes USING btree (product);


--
-- Name: idx_vulncheck_cpes_uri; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_cpes_uri ON cve.vulncheck_cpes USING btree (uri);


--
-- Name: idx_vulncheck_cpes_vendor; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_cpes_vendor ON cve.vulncheck_cpes USING btree (vendor);


--
-- Name: idx_vulncheck_cpes_vulncheck_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_cpes_vulncheck_id ON cve.vulncheck_cpes USING btree (vulncheck_id);


--
-- Name: idx_vulncheck_cvss2_extra_vulncheck_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_cvss2_extra_vulncheck_id ON cve.vulncheck_cvss2_extras USING btree (vulncheck_id);


--
-- Name: idx_vulncheck_cvss3_vulncheck_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_cvss3_vulncheck_id ON cve.vulncheck_cvss3 USING btree (vulncheck_id);


--
-- Name: idx_vulncheck_cvss40_vulncheck_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_cvss40_vulncheck_id ON cve.vulncheck_cvss40 USING btree (vulncheck_id);


--
-- Name: idx_vulncheck_cwes_vulncheck_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_cwes_vulncheck_id ON cve.vulncheck_cwes USING btree (vulncheck_id);


--
-- Name: idx_vulncheck_descriptions_vulncheck_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_descriptions_vulncheck_id ON cve.vulncheck_descriptions USING btree (vulncheck_id);


--
-- Name: idx_vulncheck_references_vulncheck_id; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulncheck_references_vulncheck_id ON cve.vulncheck_references USING btree (vulncheck_id);


--
-- Name: idx_vulnchecks_cveid; Type: INDEX; Schema: cve; Owner: vulnfeed_ingest
--

CREATE INDEX idx_vulnchecks_cveid ON cve.vulnchecks USING btree (cve_id);


--
-- Name: idx_advisories_definition_id; Type: INDEX; Schema: oval; Owner: vulnfeed_ingest
--

CREATE INDEX idx_advisories_definition_id ON oval.advisories USING btree (definition_id);


--
-- Name: idx_bugzillas_advisory_id; Type: INDEX; Schema: oval; Owner: vulnfeed_ingest
--

CREATE INDEX idx_bugzillas_advisory_id ON oval.bugzillas USING btree (advisory_id);


--
-- Name: idx_component_resolution_id; Type: INDEX; Schema: oval; Owner: vulnfeed_ingest
--

CREATE INDEX idx_component_resolution_id ON oval.components USING btree (resolution_id);


--
-- Name: idx_cpes_advisory_id; Type: INDEX; Schema: oval; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cpes_advisory_id ON oval.cpes USING btree (advisory_id);


--
-- Name: idx_cves_advisory_id; Type: INDEX; Schema: oval; Owner: vulnfeed_ingest
--

CREATE INDEX idx_cves_advisory_id ON oval.cves USING btree (advisory_id);


--
-- Name: idx_debian_definition_id; Type: INDEX; Schema: oval; Owner: vulnfeed_ingest
--

CREATE INDEX idx_debian_definition_id ON oval.debians USING btree (definition_id);


--
-- Name: idx_definition_root_id; Type: INDEX; Schema: oval; Owner: vulnfeed_ingest
--

CREATE INDEX idx_definition_root_id ON oval.definitions USING btree (root_id);


--
-- Name: idx_fetch_meta_deleted_at; Type: INDEX; Schema: oval; Owner: vulnfeed_ingest
--

CREATE INDEX idx_fetch_meta_deleted_at ON oval.fetch_meta USING btree (deleted_at);


--
-- Name: idx_packages_definition_id; Type: INDEX; Schema: oval; Owner: vulnfeed_ingest
--

CREATE INDEX idx_packages_definition_id ON oval.packages USING btree (definition_id);


--
-- Name: idx_packages_name; Type: INDEX; Schema: oval; Owner: vulnfeed_ingest
--

CREATE INDEX idx_packages_name ON oval.packages USING btree (name);


--
-- Name: idx_reference_definition_id; Type: INDEX; Schema: oval; Owner: vulnfeed_ingest
--

CREATE INDEX idx_reference_definition_id ON oval."references" USING btree (definition_id);


--
-- Name: idx_resolution_advisory_id; Type: INDEX; Schema: oval; Owner: vulnfeed_ingest
--

CREATE INDEX idx_resolution_advisory_id ON oval.resolutions USING btree (advisory_id);


--
-- Name: SCHEMA cpe; Type: ACL; Schema: -; Owner: vulnfeed_ingest
--

GRANT USAGE ON SCHEMA cpe TO vulnfeed_serve;


--
-- Name: SCHEMA cve; Type: ACL; Schema: -; Owner: vulnfeed_ingest
--

GRANT USAGE ON SCHEMA cve TO vulnfeed_serve;


--
-- Name: SCHEMA meta; Type: ACL; Schema: -; Owner: vulnfeed_ingest
--

GRANT USAGE ON SCHEMA meta TO vulnfeed_serve;


--
-- Name: SCHEMA msrc; Type: ACL; Schema: -; Owner: vulnfeed_ingest
--

GRANT USAGE ON SCHEMA msrc TO vulnfeed_serve;


--
-- Name: SCHEMA oval; Type: ACL; Schema: -; Owner: vulnfeed_ingest
--

GRANT USAGE ON SCHEMA oval TO vulnfeed_serve;


--
-- Name: TABLE categorized_cpes; Type: ACL; Schema: cpe; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cpe.categorized_cpes TO vulnfeed_serve;


--
-- Name: TABLE fetch_meta; Type: ACL; Schema: cpe; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cpe.fetch_meta TO vulnfeed_serve;


--
-- Name: TABLE cisco_bug_ids; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.cisco_bug_ids TO vulnfeed_serve;


--
-- Name: TABLE cisco_cwe_ids; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.cisco_cwe_ids TO vulnfeed_serve;


--
-- Name: TABLE cisco_products; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.cisco_products TO vulnfeed_serve;


--
-- Name: TABLE cisco_references; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.cisco_references TO vulnfeed_serve;


--
-- Name: TABLE ciscos; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.ciscos TO vulnfeed_serve;


--
-- Name: TABLE euvd_aliases; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.euvd_aliases TO vulnfeed_serve;


--
-- Name: TABLE euvd_references; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.euvd_references TO vulnfeed_serve;


--
-- Name: TABLE euvds; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.euvds TO vulnfeed_serve;


--
-- Name: TABLE fetch_meta; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.fetch_meta TO vulnfeed_serve;


--
-- Name: TABLE fortinet_cpes; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.fortinet_cpes TO vulnfeed_serve;


--
-- Name: TABLE fortinet_cvss3; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.fortinet_cvss3 TO vulnfeed_serve;


--
-- Name: TABLE fortinet_cwes; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.fortinet_cwes TO vulnfeed_serve;


--
-- Name: TABLE fortinet_references; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.fortinet_references TO vulnfeed_serve;


--
-- Name: TABLE fortinets; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.fortinets TO vulnfeed_serve;


--
-- Name: TABLE jvn_certs; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.jvn_certs TO vulnfeed_serve;


--
-- Name: TABLE jvn_cpes; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.jvn_cpes TO vulnfeed_serve;


--
-- Name: TABLE jvn_cvss2; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.jvn_cvss2 TO vulnfeed_serve;


--
-- Name: TABLE jvn_cvss3; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.jvn_cvss3 TO vulnfeed_serve;


--
-- Name: TABLE jvn_references; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.jvn_references TO vulnfeed_serve;


--
-- Name: TABLE jvns; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.jvns TO vulnfeed_serve;


--
-- Name: TABLE mitre_configuration_supporting_media; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_configuration_supporting_media TO vulnfeed_serve;


--
-- Name: TABLE mitre_configurations; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_configurations TO vulnfeed_serve;


--
-- Name: TABLE mitre_containers; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_containers TO vulnfeed_serve;


--
-- Name: TABLE mitre_credits; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_credits TO vulnfeed_serve;


--
-- Name: TABLE mitre_cve_metadata; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_cve_metadata TO vulnfeed_serve;


--
-- Name: TABLE mitre_description_supporting_media; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_description_supporting_media TO vulnfeed_serve;


--
-- Name: TABLE mitre_descriptions; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_descriptions TO vulnfeed_serve;


--
-- Name: TABLE mitre_exploit_supporting_media; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_exploit_supporting_media TO vulnfeed_serve;


--
-- Name: TABLE mitre_exploits; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_exploits TO vulnfeed_serve;


--
-- Name: TABLE mitre_impact_description_supporting_media; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_impact_description_supporting_media TO vulnfeed_serve;


--
-- Name: TABLE mitre_impact_descriptions; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_impact_descriptions TO vulnfeed_serve;


--
-- Name: TABLE mitre_impacts; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_impacts TO vulnfeed_serve;


--
-- Name: TABLE mitre_metric_cvss2; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_metric_cvss2 TO vulnfeed_serve;


--
-- Name: TABLE mitre_metric_cvss30; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_metric_cvss30 TO vulnfeed_serve;


--
-- Name: TABLE mitre_metric_cvss31; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_metric_cvss31 TO vulnfeed_serve;


--
-- Name: TABLE mitre_metric_cvss40; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_metric_cvss40 TO vulnfeed_serve;


--
-- Name: TABLE mitre_metric_kevs; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_metric_kevs TO vulnfeed_serve;


--
-- Name: TABLE mitre_metric_others; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_metric_others TO vulnfeed_serve;


--
-- Name: TABLE mitre_metric_scenarios; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_metric_scenarios TO vulnfeed_serve;


--
-- Name: TABLE mitre_metric_ssvcs; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_metric_ssvcs TO vulnfeed_serve;


--
-- Name: TABLE mitre_metrics; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_metrics TO vulnfeed_serve;


--
-- Name: TABLE mitre_problem_type_description_references; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_problem_type_description_references TO vulnfeed_serve;


--
-- Name: TABLE mitre_problem_type_descriptions; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_problem_type_descriptions TO vulnfeed_serve;


--
-- Name: TABLE mitre_problem_types; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_problem_types TO vulnfeed_serve;


--
-- Name: TABLE mitre_product_cpes; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_product_cpes TO vulnfeed_serve;


--
-- Name: TABLE mitre_product_modules; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_product_modules TO vulnfeed_serve;


--
-- Name: TABLE mitre_product_platforms; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_product_platforms TO vulnfeed_serve;


--
-- Name: TABLE mitre_product_program_files; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_product_program_files TO vulnfeed_serve;


--
-- Name: TABLE mitre_product_program_routines; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_product_program_routines TO vulnfeed_serve;


--
-- Name: TABLE mitre_product_version_changes; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_product_version_changes TO vulnfeed_serve;


--
-- Name: TABLE mitre_product_versions; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_product_versions TO vulnfeed_serve;


--
-- Name: TABLE mitre_products; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_products TO vulnfeed_serve;


--
-- Name: TABLE mitre_provider_metadata; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_provider_metadata TO vulnfeed_serve;


--
-- Name: TABLE mitre_references; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_references TO vulnfeed_serve;


--
-- Name: TABLE mitre_solution_supporting_media; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_solution_supporting_media TO vulnfeed_serve;


--
-- Name: TABLE mitre_solutions; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_solutions TO vulnfeed_serve;


--
-- Name: TABLE mitre_tags; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_tags TO vulnfeed_serve;


--
-- Name: TABLE mitre_taxonomy_mappings; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_taxonomy_mappings TO vulnfeed_serve;


--
-- Name: TABLE mitre_taxonomy_relations; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_taxonomy_relations TO vulnfeed_serve;


--
-- Name: TABLE mitre_timelines; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_timelines TO vulnfeed_serve;


--
-- Name: TABLE mitre_workaround_supporting_media; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_workaround_supporting_media TO vulnfeed_serve;


--
-- Name: TABLE mitre_workarounds; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitre_workarounds TO vulnfeed_serve;


--
-- Name: TABLE mitres; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.mitres TO vulnfeed_serve;


--
-- Name: TABLE nvd_certs; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.nvd_certs TO vulnfeed_serve;


--
-- Name: TABLE nvd_cpes; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.nvd_cpes TO vulnfeed_serve;


--
-- Name: TABLE nvd_cvss2_extras; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.nvd_cvss2_extras TO vulnfeed_serve;


--
-- Name: TABLE nvd_cvss3; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.nvd_cvss3 TO vulnfeed_serve;


--
-- Name: TABLE nvd_cvss40; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.nvd_cvss40 TO vulnfeed_serve;


--
-- Name: TABLE nvd_cwes; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.nvd_cwes TO vulnfeed_serve;


--
-- Name: TABLE nvd_descriptions; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.nvd_descriptions TO vulnfeed_serve;


--
-- Name: TABLE nvd_env_cpes; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.nvd_env_cpes TO vulnfeed_serve;


--
-- Name: TABLE nvd_references; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.nvd_references TO vulnfeed_serve;


--
-- Name: TABLE nvds; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.nvds TO vulnfeed_serve;


--
-- Name: TABLE paloalto_configurations; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.paloalto_configurations TO vulnfeed_serve;


--
-- Name: TABLE paloalto_cvss3; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.paloalto_cvss3 TO vulnfeed_serve;


--
-- Name: TABLE paloalto_cvss40; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.paloalto_cvss40 TO vulnfeed_serve;


--
-- Name: TABLE paloalto_descriptions; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.paloalto_descriptions TO vulnfeed_serve;


--
-- Name: TABLE paloalto_exploits; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.paloalto_exploits TO vulnfeed_serve;


--
-- Name: TABLE paloalto_impacts; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.paloalto_impacts TO vulnfeed_serve;


--
-- Name: TABLE paloalto_problem_types; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.paloalto_problem_types TO vulnfeed_serve;


--
-- Name: TABLE paloalto_products; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.paloalto_products TO vulnfeed_serve;


--
-- Name: TABLE paloalto_references; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.paloalto_references TO vulnfeed_serve;


--
-- Name: TABLE paloalto_solutions; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.paloalto_solutions TO vulnfeed_serve;


--
-- Name: TABLE paloalto_workarounds; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.paloalto_workarounds TO vulnfeed_serve;


--
-- Name: TABLE paloaltos; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.paloaltos TO vulnfeed_serve;


--
-- Name: TABLE vulncheck_certs; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.vulncheck_certs TO vulnfeed_serve;


--
-- Name: TABLE vulncheck_cpes; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.vulncheck_cpes TO vulnfeed_serve;


--
-- Name: TABLE vulncheck_cvss2_extras; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.vulncheck_cvss2_extras TO vulnfeed_serve;


--
-- Name: TABLE vulncheck_cvss3; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.vulncheck_cvss3 TO vulnfeed_serve;


--
-- Name: TABLE vulncheck_cvss40; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.vulncheck_cvss40 TO vulnfeed_serve;


--
-- Name: TABLE vulncheck_cwes; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.vulncheck_cwes TO vulnfeed_serve;


--
-- Name: TABLE vulncheck_descriptions; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.vulncheck_descriptions TO vulnfeed_serve;


--
-- Name: TABLE vulncheck_references; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.vulncheck_references TO vulnfeed_serve;


--
-- Name: TABLE vulnchecks; Type: ACL; Schema: cve; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE cve.vulnchecks TO vulnfeed_serve;


--
-- Name: TABLE source_status; Type: ACL; Schema: meta; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE meta.source_status TO vulnfeed_serve;


--
-- Name: TABLE kb_supersedence; Type: ACL; Schema: msrc; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE msrc.kb_supersedence TO vulnfeed_serve;


--
-- Name: TABLE load_meta; Type: ACL; Schema: msrc; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE msrc.load_meta TO vulnfeed_serve;


--
-- Name: TABLE schema_migrations; Type: ACL; Schema: msrc; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE msrc.schema_migrations TO vulnfeed_serve;


--
-- Name: TABLE vulnerabilities; Type: ACL; Schema: msrc; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE msrc.vulnerabilities TO vulnfeed_serve;


--
-- Name: TABLE advisories; Type: ACL; Schema: oval; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE oval.advisories TO vulnfeed_serve;


--
-- Name: TABLE bugzillas; Type: ACL; Schema: oval; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE oval.bugzillas TO vulnfeed_serve;


--
-- Name: TABLE components; Type: ACL; Schema: oval; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE oval.components TO vulnfeed_serve;


--
-- Name: TABLE cpes; Type: ACL; Schema: oval; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE oval.cpes TO vulnfeed_serve;


--
-- Name: TABLE cves; Type: ACL; Schema: oval; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE oval.cves TO vulnfeed_serve;


--
-- Name: TABLE debians; Type: ACL; Schema: oval; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE oval.debians TO vulnfeed_serve;


--
-- Name: TABLE definitions; Type: ACL; Schema: oval; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE oval.definitions TO vulnfeed_serve;


--
-- Name: TABLE fetch_meta; Type: ACL; Schema: oval; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE oval.fetch_meta TO vulnfeed_serve;


--
-- Name: TABLE packages; Type: ACL; Schema: oval; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE oval.packages TO vulnfeed_serve;


--
-- Name: TABLE "references"; Type: ACL; Schema: oval; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE oval."references" TO vulnfeed_serve;


--
-- Name: TABLE resolutions; Type: ACL; Schema: oval; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE oval.resolutions TO vulnfeed_serve;


--
-- Name: TABLE roots; Type: ACL; Schema: oval; Owner: vulnfeed_ingest
--

GRANT SELECT ON TABLE oval.roots TO vulnfeed_serve;


--
-- Name: DEFAULT PRIVILEGES FOR SCHEMAS; Type: DEFAULT ACL; Schema: -; Owner: vulnfeed_ingest
--

ALTER DEFAULT PRIVILEGES FOR ROLE vulnfeed_ingest GRANT USAGE ON SCHEMAS TO vulnfeed_serve;


--
-- Name: DEFAULT PRIVILEGES FOR TABLES; Type: DEFAULT ACL; Schema: -; Owner: vulnfeed_ingest
--

ALTER DEFAULT PRIVILEGES FOR ROLE vulnfeed_ingest GRANT SELECT ON TABLES TO vulnfeed_serve;


--
-- PostgreSQL database dump complete
--

\unrestrict ay1Gf6m72c8fyyTHfZagVF5lTVZimsRtGZrrxjpYgY55htspjl8CnwtaZcJVrdM

