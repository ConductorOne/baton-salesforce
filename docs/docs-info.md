While developing the connector, please fill out this form. This information is needed to write docs and to help other users set up the connector.

## Connector capabilities

1. What resources does the connector sync?

    - Users (standard and optionally non-standard)
    - Groups
    - Permission sets
    - Permission set groups
    - Roles
    - Profiles
    - Connected apps
    - Territories (opt-in; requires Enterprise Territory Management 2.0 to be enabled in the Salesforce org)
    - Agents (opt-in; requires Agentforce or Einstein Bots to be enabled in the Salesforce org)

2. Can the connector provision any resources? If so, which ones? 

    Yes, Accounts, Groups, Roles, Permission sets, Permission set groups, Profiles, and Territories. Accounts are deprovisioned by deactivating the user.

## Connector credentials 

1. What credentials or information are needed to set up the connector? (For example, API key, client ID and secret, domain, etc.)

    - **Instance URL**: Your Salesforce domain (e.g., `acme.my.salesforce.com`).
    - **Salesforce Username**: The username for the Salesforce account.
    - **Salesforce Password**: The password for the Salesforce account.
    - **Security Token**: Required for a C1-hosted connector. Optional only for a self-hosted connector running inside an IP range the org trusts.

2. For each item in the list above: 

   * How does a user create or look up that credential or info? Please include links to (non-gated) documentation, screenshots (of the UI or of gated docs), or a video of the process. 

        *   **Instance URL**: This is the domain of your Salesforce organization. You can find it in your browser's address bar when you are logged into Salesforce (e.g., `https://your-domain.my.salesforce.com`).
        *   **Salesforce Username & Password**: These are the standard login credentials for the Salesforce user account that will be used for the integration.
        *   **Security Token**: Required for a C1-hosted connector; optional only for a self-hosted connector inside a trusted IP range. If the user's password is changed, Salesforce automatically sends a new security token via email.
        *   [Salesforce Documentation: Reset Your Security Token](https://help.salesforce.com/s/articleView?id=sf.user_security_token.htm&type=5)

   * Does the credential need any specific scopes or permissions? If so, list them here. 

        The connector user needs these system permissions:

        *   **API Enabled** and **Manage Users**.
        *   **Customize Application**, only if syncing connected apps.
        *   **Use Any API Auth**, only if authenticating with a username and password (required by Salesforce for SOAP API `login()` from December 1, 2026).

    * If applicable: Is the list of scopes or permissions different to sync (read) versus provision (read-write)? If so, list the difference here. 

        *   **Sync (Read-only)**: Requires read permissions for Users, Groups, Roles, Profiles, Permission Sets, Connected Apps, and Territories (if Enterprise Territory Management 2.0 is enabled).
        *   **Provisioning (Read-write)**: In addition to the sync permissions, it requires:
        *   **Manage Roles**, to assign and revoke roles.
        *   **Manage Territories**, to add and remove users from territories (only if Enterprise Territory Management 2.0 is enabled).
