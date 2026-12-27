# dimmi on Railway

Railway makes templates from projects, so [`.railway/railway.ts`](.railway/railway.ts) describes the project.

1. Make an empty project, then apply the file from this directory:

   ```bash
   npm install --no-save railway
   railway login
   railway link
   railway config plan
   railway config apply
   ```

2. Give the `dimmi` service a public domain on port 8080, set `DIMMI_INSTALL__OWNER__EMAIL`, and deploy.
3. Sign in with that email and the value of `DIMMI_INSTALL__OWNER__PASSWORD`.
4. In the project's settings, choose **Generate Template from Project**. Check that generated secrets are still functions such as `${{secret(32)}}` and not the values of this project, and that the owner's email is empty and required.
5. Deploy the template once into a new project before publishing it.

`install` runs as the pre-deploy command of every deploy. Uploads live in the `files` bucket and the app hands them out under its own address, so the bucket stays private.
