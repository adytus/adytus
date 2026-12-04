export const CURRENT_RELEASE_ID = '1.3.0';

export const RELEASE_NOTES = {
	id: CURRENT_RELEASE_ID,
	title: "What's new in Adytus 1.3",
	summary:
		'Adytus 1.3 makes it easier to find your files, export chats, and see how your data is handled.',
	highlights: [
		{
			title: 'Files and chat exports',
			description: 'Find attachments and generated documents in Chat files. Export the conversation as Markdown or ZIP.'
		},
		{
			title: 'NEAR AI inference receipts',
			description: 'See which models are powered by NEAR AI and inspect the checks for each inference call.'
		},
		{
			title: 'Encryption status in Settings',
			description: 'See how your data is handled by the client, server, inference GPU, and chat storage.'
		},
		{
			title: 'Homepage and sign-in',
			description: 'Explore Adytus from the public homepage and get to your workspace with a cleaner sign-in flow.'
		}
	]
};
